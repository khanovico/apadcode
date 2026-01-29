#!/usr/bin/env python3
"""
LiveKit voice worker that joins every incoming room/job and
orchestrates the interview flow with greeter and interviewer agents.

Usage:
    python run.py start

Required env:
    LIVEKIT_URL, LIVEKIT_API_KEY, LIVEKIT_API_SECRET, OPENAI_API_KEY

Optional env:
    GREETER_VOICE (default: "marin")
    MONGO_CONN_STR (for updating candidate_invites)
    AWS_REGION / AWS_DEFAULT_REGION, AWS_S3_BUCKET / S3_BUCKET (for transcript upload)
    AWS_ENDPOINT_URL, AWS_S3_FORCE_PATH_STYLE (optional; for MinIO/local S3)
    RMQ_CONN_STR (for publishing evaluation jobs)
"""

import asyncio
import json
import logging
import os
import sys
from datetime import datetime

from livekit import agents
from livekit.agents import JobContext, WorkerOptions, cli
from livekit.agents.voice import AgentSession
from livekit.plugins import openai, silero

from bson import ObjectId

from core.mongo.client import MongoClient
from core.transcript.formatter import TranscriptFormatter
from core.rabbitmq.client import RabbitMQClient
from core.rabbitmq.channel import close_channel, get_channel
from core.rabbitmq.consumer import declare_queue
from core.rabbitmq.publisher import PublishOptions, publish
from core.s3.client import create_s3_client, load_s3_config, upload_json_file
from agent.greeter.agent import GreeterAgent
from agent.evaluator.agent import EvaluatorAgent

logger = logging.getLogger(__name__)
DEFAULT_VOICE = os.getenv("GREETER_VOICE", "marin")

_mongo_client: MongoClient | None = None
_s3_client = None
_s3_bucket: str | None = None
_rmq_client: RabbitMQClient | None = None

EVALUATION_QUEUE = os.getenv("EVALUATION_QUEUE", "portal.candidate_invites.evaluation")


async def accept_all_jobs(job_request):
    """
    Accept every incoming job. Metadata is ignored for filtering.
    """
    await job_request.accept()


def _ensure_mongo_initialized() -> None:
    global _mongo_client
    if _mongo_client and _mongo_client.is_connected():
        return
    _mongo_client = MongoClient.create()


def _ensure_s3_initialized() -> None:
    global _s3_client, _s3_bucket
    if _s3_client and _s3_bucket:
        return
    cfg = load_s3_config()
    _s3_client = create_s3_client(cfg)
    _s3_bucket = cfg.bucket


def _ensure_rmq_initialized() -> None:
    global _rmq_client
    if _rmq_client and _rmq_client.is_connected():
        return
    _rmq_client = RabbitMQClient.create()


def _publish_evaluation_job(*, workspace_id: str, invite_id: str, room_name: str) -> None:
    _ensure_rmq_initialized()

    channel = get_channel(_rmq_client)
    try:
        declare_queue(channel, EVALUATION_QUEUE, durable=True)
    finally:
        close_channel(channel)

    payload = json.dumps({
        "inviteId": invite_id,
        "workspaceId": workspace_id,
        "roomName": room_name,
    }).encode("utf-8")

    publish(_rmq_client, payload, PublishOptions(exchange="", routing_key=EVALUATION_QUEUE))


def _update_invite_after_transcript_upload(
    *,
    workspace_id: str,
    invite_id: str,
    room_name: str,
    transcript_uri: str,
) -> None:
    _ensure_mongo_initialized()

    coll = _mongo_client.database["candidate_invites"]
    now = datetime.utcnow()
    res = coll.update_one(
        {"_id": ObjectId(invite_id), "workspaceId": ObjectId(workspace_id)},
        {
            "$set": {
                "status": "evaluating",
                "transcript": transcript_uri,
                "roomName": room_name,
                "updatedAt": now,
            }
        },
    )
    if res.matched_count == 0:
        raise RuntimeError("candidate_invites doc not found for transcript update")


def _mark_invite_failed(*, workspace_id: str, invite_id: str, stage: str, message: str) -> None:
    try:
        _ensure_mongo_initialized()
    except Exception:
        return

    coll = _mongo_client.database["candidate_invites"]
    now = datetime.utcnow()
    coll.update_one(
        {"_id": ObjectId(invite_id), "workspaceId": ObjectId(workspace_id)},
        {
            "$set": {
                "status": "failed",
                "result": {
                    "error": {
                        "stage": stage,
                        "message": message,
                        "occurred_at": now.isoformat() + "Z",
                    }
                },
                "updatedAt": now,
            }
        },
    )


async def save_transcript(ctx: JobContext, session: AgentSession, problem_data: dict | None, final_code: str | None = None, code_language: str | None = None) -> None:
    """On session close: upload transcript to S3 and mark invite as evaluating."""
    try:
        room_name = ctx.room.name if ctx.room else "unknown"
        _ensure_s3_initialized()

        formatted_transcript = TranscriptFormatter.format_transcript(
            session.history,
            room_name=room_name,
            problem_data=problem_data,
        )

        # Add final code and language to transcript if available
        if final_code:
            formatted_transcript["final_code"] = final_code
        if code_language:
            formatted_transcript["code_language"] = code_language

        # Persist room/session identifiers for reliable retrieval from portal-backend.
        if problem_data:
            workspace_id = problem_data.get("workspace_id")
            invite_id = problem_data.get("invite_id")
            test_id = problem_data.get("test_id")
            if workspace_id:
                formatted_transcript["workspace_id"] = workspace_id
            if invite_id:
                formatted_transcript["invite_id"] = invite_id
            if test_id:
                formatted_transcript["test_id"] = test_id

        # Mark as final transcript snapshot (portal-backend waits for this).
        formatted_transcript["final"] = True

        workspace_id = formatted_transcript.get("workspace_id")
        invite_id = formatted_transcript.get("invite_id")
        if not workspace_id or not invite_id:
            logger.error("Missing workspace_id/invite_id in room metadata; cannot upload transcript or update invite")
            return

        transcript_text = formatted_transcript.get("text_format", "")
        if not transcript_text:
            _mark_invite_failed(
                workspace_id=workspace_id,
                invite_id=invite_id,
                stage="transcript",
                message="Transcript missing text_format",
            )
            return

        ts = datetime.utcnow().strftime("%Y%m%dT%H%M%SZ")
        key = f"workspaces/{workspace_id}/invites/{invite_id}/transcripts/{room_name}-{ts}.json"
        upload_json_file(_s3_client, _s3_bucket, key, formatted_transcript)

        transcript_uri = f"s3://{_s3_bucket}/{key}"
        _update_invite_after_transcript_upload(
            workspace_id=workspace_id,
            invite_id=invite_id,
            room_name=room_name,
            transcript_uri=transcript_uri,
        )
        try:
            _publish_evaluation_job(
                workspace_id=workspace_id,
                invite_id=invite_id,
                room_name=room_name,
            )
        except Exception as e:
            _mark_invite_failed(
                workspace_id=workspace_id,
                invite_id=invite_id,
                stage="evaluation_queue",
                message=str(e),
            )
            raise
        logger.info(f"Transcript uploaded and invite marked evaluating for room: {room_name}")
    except Exception as e:
        try:
            if problem_data:
                workspace_id = problem_data.get("workspace_id")
                invite_id = problem_data.get("invite_id")
                if workspace_id and invite_id:
                    _mark_invite_failed(
                        workspace_id=workspace_id,
                        invite_id=invite_id,
                        stage="transcript_upload",
                        message=str(e),
                    )
        except Exception:
            pass
        logger.error(f"Error uploading transcript: {e}")


async def entrypoint(ctx: JobContext):
    """
    Connect to the room and start with the greeter agent.
    """
    global _mongo_client
    
    room_name = ctx.room.name if ctx.room else "unknown"
    logger.info(f"Interview worker accepted job for room: {room_name}")

    # Fail fast: this pipeline requires Mongo (invite updates), S3 (transcript upload), and RMQ (evaluation queue).
    try:
        _ensure_mongo_initialized()
        _ensure_s3_initialized()
        _ensure_rmq_initialized()
    except Exception as e:
        logger.critical(f"Startup requirement missing (Mongo/S3/RMQ). Refusing to run job: {e}", exc_info=True)
        raise

    await ctx.connect()
    logger.info(f"Connected to room: {room_name}")

    problem_data = None
    try:
        if ctx.room and ctx.room.metadata:
            problem_data = json.loads(ctx.room.metadata)
            logger.info(f"Problem loaded: {problem_data.get('title', 'Unknown')}")
    except Exception as e:
        logger.error(f"Failed to parse room metadata: {e}")

    pipeline_llm = openai.LLM(
        model="gpt-4o",
        temperature=0.2,
    )
    pipeline_stt = openai.STT()
    pipeline_tts = openai.TTS(voice=DEFAULT_VOICE)
    vad = silero.VAD.load()

    # Configure session with interruptions enabled
    # This allows users to interrupt the agent while it's speaking
    session = AgentSession(
        llm=pipeline_llm,
        stt=pipeline_stt,
        tts=pipeline_tts,
        vad=vad,
        allow_interruptions=True,  # Enable user interruptions during agent speech
    )

    greeter_agent = GreeterAgent(problem_data=problem_data)

    await session.start(agent=greeter_agent, room=ctx.room)
    logger.info(f"Started greeter agent for problem: {problem_data.get('title', 'Unknown') if problem_data else 'No problem data'}")

    evaluator_active = False
    final_code: str | None = None
    code_language: str = "python"

    async def handle_evaluate_code(rpc_invocation):
        """Handle code evaluation request from frontend."""
        try:
            payload = json.loads(rpc_invocation.payload)
            code = payload.get("code", "")
            language = payload.get("language", "python")
            
            if not code:
                return json.dumps({"error": "No code provided"})
            
            logger.info(f"Received code evaluation request for language: {language}")
            
            current_agent = getattr(session, 'agent', None)
            chat_ctx = getattr(current_agent, 'chat_ctx', None) if current_agent else None
            
            evaluator_agent = EvaluatorAgent(problem_data=problem_data, chat_ctx=chat_ctx)
            evaluator_agent.set_code(code)
            
            session.update_agent(evaluator_agent)
            
            return json.dumps({
                "success": True,
                "message": "Code evaluation started",
            })
        except Exception as e:
            logger.error(f"Error handling code evaluation: {e}", exc_info=True)
            return json.dumps({"error": str(e)})

    async def handle_evaluate_code_run(rpc_invocation):
        """Handle code run evaluation request from frontend."""
        try:
            payload = json.loads(rpc_invocation.payload)
            code = payload.get("code", "")
            language = payload.get("language", "python")
            success = payload.get("success", False)
            output = payload.get("output", "")
            error = payload.get("error", "")
            
            if not code:
                return json.dumps({"error": "No code provided"})
            
            logger.info(f"Received code run evaluation request for language: {language}, success: {success}")
            
            current_agent = getattr(session, 'agent', None)
            chat_ctx = getattr(current_agent, 'chat_ctx', None) if current_agent else None
            
            nonlocal evaluator_active, final_code, code_language
            
            final_code = code
            code_language = language
            
            if not evaluator_active:
                evaluator_agent = EvaluatorAgent(
                    problem_data=problem_data,
                    chat_ctx=chat_ctx,
                )
                evaluator_agent.set_code_run(code, language, success, output, error)
                session.update_agent(evaluator_agent)
                evaluator_active = True
                logger.info("Switched to evaluator agent (first run)")
            else:
                current_agent = getattr(session, 'agent', None)
                if current_agent and isinstance(current_agent, EvaluatorAgent):
                    current_agent.set_code_run(code, language, success, output, error)
                    await current_agent.evaluate_code_run()
                else:
                    evaluator_agent = EvaluatorAgent(
                        problem_data=problem_data,
                        chat_ctx=chat_ctx,
                    )
                    evaluator_agent.set_code_run(code, language, success, output, error)
                    session.update_agent(evaluator_agent)
                    logger.info("Switched back to evaluator agent (from interviewer)")
            
            return json.dumps({
                "success": True,
                "message": "Code run evaluation processed",
            })
        except Exception as e:
            logger.error(f"Error handling code run evaluation: {e}", exc_info=True)
            return json.dumps({"error": str(e)})
    
    ctx.room.local_participant.register_rpc_method("evaluate_code", handle_evaluate_code)
    logger.info("Registered RPC method: evaluate_code")
    
    ctx.room.local_participant.register_rpc_method("evaluate_code_run", handle_evaluate_code_run)
    logger.info("Registered RPC method: evaluate_code_run")

    transcript_saved = False

    async def save_transcript_once():
        nonlocal transcript_saved, final_code, code_language
        if not transcript_saved:
            transcript_saved = True
            await save_transcript(ctx, session, problem_data, final_code, code_language)

    @session.on("close")
    def on_session_close():
        logger.info(f"Session close event received for room: {room_name}")
        asyncio.create_task(save_transcript_once())

    async def shutdown_handler():
        await save_transcript_once()
    
    ctx.add_shutdown_callback(shutdown_handler)

    try:
        while True:
            await asyncio.sleep(1)
    except asyncio.CancelledError:
        pass
    finally:
        await save_transcript_once()
        try:
            await session.close()
        except Exception as e:
            logger.error(f"Error closing session: {e}")
        logger.info(f"Interview worker finished for room: {room_name}")


def main():
    global _mongo_client, _s3_client, _s3_bucket

    print("\n" + "=" * 50)
    print("LIVEKIT INTERVIEW STARTER WORKER")
    print("=" * 50)
    print(f"Started: {datetime.utcnow().isoformat()}Z")
    print(f"Voice: {DEFAULT_VOICE}")

    try:
        _ensure_mongo_initialized()
        print("MongoDB connected - invite updates enabled")
    except Exception as e:
        logger.critical(f"MongoDB connection failed. Refusing to start: {e}", exc_info=True)
        print("MongoDB not connected - refusing to start")
        sys.exit(1)

    try:
        _ensure_s3_initialized()
        print(f"S3 configured - bucket: {_s3_bucket}")
    except Exception as e:
        logger.critical(f"S3 configuration failed. Refusing to start: {e}", exc_info=True)
        print("S3 not configured - refusing to start")
        sys.exit(1)

    try:
        _ensure_rmq_initialized()
        print("RabbitMQ connected - evaluation queue publishing enabled")
    except Exception as e:
        logger.critical(f"RabbitMQ connection failed. Refusing to start: {e}", exc_info=True)
        print("RabbitMQ not connected - refusing to start")
        sys.exit(1)

    print("\nWaiting for incoming rooms...\n")

    worker = WorkerOptions(
        entrypoint_fnc=entrypoint,
        request_fnc=accept_all_jobs
    )
    cli.run_app(worker)


if __name__ == "__main__":
    if len(os.sys.argv) == 1:
        os.sys.argv.append("start")
    main()
