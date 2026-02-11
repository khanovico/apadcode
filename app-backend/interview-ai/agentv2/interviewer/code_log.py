from __future__ import annotations

import json
import logging
import os
from dataclasses import dataclass, field
from threading import Event, Lock, Thread
from typing import Callable

from agentv2.contracts import CandidateCodeLogPayload
from agentv2.contracts.json_types import optional_str, require_json_object
from core.rabbitmq.channel import close_channel, get_channel
from core.rabbitmq.client import RabbitMQClient
from core.rabbitmq.consumer import bind_queue, declare_queue
from pika.channel import Channel

logger = logging.getLogger(__name__)

CODE_LOG_EXCHANGE = os.getenv("CODE_LOG_EXCHANGE", "portal.code_runs")
CODE_LOG_ROUTING_KEY_TEMPLATE = "workspace.{workspace_id}.session.{session_id}"


@dataclass(slots=True)
class CodeLogBook:
    """
    In-memory buffer for candidate code execution logs.

    This stays per-session and is filled by the worker-level code log
    subscriber (RabbitMQ). Orchestration/interviewer layers can read
    from here without coupling to a transport.
    """
    _logs: dict[str, list[CandidateCodeLogPayload]] = field(default_factory=dict)
    _lock: Lock = field(default_factory=Lock)

    def append(self, entry: CandidateCodeLogPayload) -> None:
        with self._lock:
            self._logs.setdefault(entry.problem_id, []).append(entry)

    def get_for_problem(self, problem_id: str) -> tuple[CandidateCodeLogPayload, ...]:
        with self._lock:
            return tuple(self._logs.get(problem_id, []))

    def snapshot(self) -> dict[str, tuple[CandidateCodeLogPayload, ...]]:
        with self._lock:
            return {pid: tuple(entries) for pid, entries in self._logs.items()}


@dataclass(slots=True)
class CodeLogSubscriber:
    """
    RabbitMQ subscriber that buffers code run logs into CodeLogBooks.

    Design notes:
    - One subscriber runs per worker process.
    - Each LiveKit session registers a routing key (workspace + session).
    - A single queue/channel receives all bound session events.
    - Messages are dispatched to the matching CodeLogBook by session_id.
    This avoids a per-room RabbitMQ connection while keeping per-session
    isolation in memory.
    """
    # RabbitMQ exchange hosting code execution events.
    exchange: str = CODE_LOG_EXCHANGE
    # Backpressure for concurrent sessions; tweak for throughput vs. fairness.
    prefetch_count: int = 20
    # Lifecycle flags for the consumer thread.
    _stop_event: Event = field(default_factory=Event)
    _ready_event: Event = field(default_factory=Event)
    # Protects books/bindings registry updates.
    _lock: Lock = field(default_factory=Lock)
    # Shared RabbitMQ client/connection managed by the worker process.
    _client: RabbitMQClient | None = None
    # Channel and queue are owned by the consumer thread.
    _channel: Channel | None = None
    _queue_name: str | None = None
    # Background thread running BlockingConnection.start_consuming().
    _thread: Thread | None = None
    # Active session -> CodeLogBook map.
    _books: dict[str, CodeLogBook] = field(default_factory=dict)
    # Active session -> routing key map (for unbind).
    _bindings: dict[str, str] = field(default_factory=dict)

    def start(self, client: RabbitMQClient) -> None:
        """Start the background consumer loop if not already running."""
        if self._thread and self._thread.is_alive():
            return
        self._client = client
        self._stop_event.clear()
        self._ready_event.clear()
        self._thread = Thread(target=self._consume, daemon=True)
        self._thread.start()

    def register_session(self, workspace_id: str, session_id: str, code_log_book: CodeLogBook) -> None:
        """Bind the session routing key and attach a CodeLogBook buffer."""
        routing_key = CODE_LOG_ROUTING_KEY_TEMPLATE.format(
            workspace_id=workspace_id,
            session_id=session_id,
        )
        with self._lock:
            self._books[session_id] = code_log_book
            if session_id in self._bindings:
                return
            self._bindings[session_id] = routing_key
        # Bind on the consumer thread so we reuse a single channel safely.
        self._bind_routing_key(routing_key)

    def unregister_session(self, session_id: str) -> None:
        """Remove the CodeLogBook and unbind its routing key."""
        routing_key = None
        with self._lock:
            self._books.pop(session_id, None)
            routing_key = self._bindings.pop(session_id, None)
        if routing_key is not None:
            # Unbind to keep the per-worker queue lean as sessions end.
            self._unbind_routing_key(routing_key)

    def stop(self) -> None:
        """Stop the consumer thread and clear all session bindings."""
        self._stop_event.set()
        if self._client is not None and self._channel is not None:
            try:
                connection = self._client.connection
                channel = self._channel
                if hasattr(connection, "add_callback_threadsafe"):
                    connection.add_callback_threadsafe(lambda: channel.stop_consuming())
                elif hasattr(channel, "stop_consuming"):
                    channel.stop_consuming()
            except Exception:
                logger.exception("Failed to stop code log consumer")
        if self._thread and self._thread.is_alive():
            self._thread.join(timeout=2)
        with self._lock:
            self._books.clear()
            self._bindings.clear()
        self._ready_event.clear()

    def _consume(self) -> None:
        """Blocking consumer loop; owns the channel/queue lifecycle."""
        if self._client is None:
            logger.error("RabbitMQ client is required for code log subscriber")
            return
        channel = None
        try:
            # Channel is created on this thread so start_consuming owns it.
            channel = get_channel(self._client)
            self._channel = channel
            # Ensure the exchange exists; producers and consumers share it.
            channel.exchange_declare(
                exchange=self.exchange,
                exchange_type="topic",
                durable=True,
                auto_delete=False,
            )
            # Exclusive, auto-delete queue keeps per-worker fan-in isolated
            # without leaving durable queues around after restarts.
            queue_ok = declare_queue(
                channel,
                name="",
                durable=False,
                auto_delete=True,
                exclusive=True,
            )
            queue_name = queue_ok.method.queue
            self._queue_name = queue_name
            # Prefetch bounds in-flight messages so a busy session
            # cannot starve others sharing this queue.
            channel.basic_qos(prefetch_count=self.prefetch_count)
            # Signal readiness so register_session can bind routing keys.
            self._ready_event.set()
            # Start consuming; binds are added dynamically via add_callback_threadsafe.
            channel.basic_consume(
                queue=queue_name,
                on_message_callback=self._handle_message,
                auto_ack=False,
            )
            channel.start_consuming()
        except Exception:
            if not self._stop_event.is_set():
                logger.exception("Code log subscriber stopped unexpectedly")
        finally:
            close_channel(channel)
            self._channel = None
            self._queue_name = None
            self._ready_event.clear()

    def _bind_routing_key(self, routing_key: str) -> None:
        """Schedule a queue binding on the consumer thread."""
        if not self._ready_event.wait(timeout=5):
            logger.error("Code log subscriber not ready; cannot bind routing key")
            return
        self._schedule(lambda: self._bind_on_channel(routing_key))

    def _unbind_routing_key(self, routing_key: str) -> None:
        """Schedule a queue unbinding on the consumer thread."""
        if not self._ready_event.wait(timeout=5):
            logger.error("Code log subscriber not ready; cannot unbind routing key")
            return
        self._schedule(lambda: self._unbind_on_channel(routing_key))

    def _bind_on_channel(self, routing_key: str) -> None:
        """Bind the routing key to the shared queue (consumer thread only)."""
        if self._channel is None or self._queue_name is None:
            return
        bind_queue(self._channel, self._queue_name, routing_key, self.exchange)

    def _unbind_on_channel(self, routing_key: str) -> None:
        """Unbind the routing key to reduce idle queue fan-in."""
        if self._channel is None or self._queue_name is None:
            return
        try:
            self._channel.queue_unbind(
                queue=self._queue_name,
                exchange=self.exchange,
                routing_key=routing_key,
            )
        except Exception:
            logger.exception("Failed to unbind code log routing key")

    def _schedule(self, callback: Callable[[], None]) -> None:
        """Run callbacks on the pika thread when possible to avoid races."""
        if self._client is None:
            return
        connection = self._client.connection
        if hasattr(connection, "add_callback_threadsafe"):
            connection.add_callback_threadsafe(callback)
        else:
            callback()

    def _handle_message(self, ch, method, _properties, body: bytes) -> None:
        """Decode the event, route it by session_id, and append to CodeLogBook."""
        try:
            data = require_json_object(json.loads(body), "code_log_event")
            session_id = optional_str(data.get("session_id"), "session_id")
            if not session_id:
                ch.basic_ack(delivery_tag=method.delivery_tag)
                return
            with self._lock:
                book = self._books.get(session_id)
            if book is None:
                ch.basic_ack(delivery_tag=method.delivery_tag)
                return
            entry = CandidateCodeLogPayload.from_json(data)
            book.append(entry)
            logger.info(
                "Code log consumed session=%s problem=%s success=%s",
                session_id,
                entry.problem_id,
                entry.success,
            )
            ch.basic_ack(delivery_tag=method.delivery_tag)
        except Exception:
            logger.exception("Failed to handle code log event")
            ch.basic_nack(delivery_tag=method.delivery_tag, requeue=False)
