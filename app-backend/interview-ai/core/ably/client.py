import asyncio
import logging
import threading
from typing import Optional

from ably import AblyRealtime


logger = logging.getLogger(__name__)


class AblyClient:
    def __init__(self, api_key: str):
        self._api_key = api_key
        self._client: Optional[AblyRealtime] = None
        self._lock = threading.Lock()
        self._initialized = False

    async def ensure_initialized(self) -> None:
        if self._initialized and self._client is not None:
            return
        
        with self._lock:
            if self._initialized and self._client is not None:
                return
            
            try:
                loop = asyncio.get_running_loop()
                self._client = AblyRealtime(key=self._api_key)
                
                connection_ready = asyncio.Event()
                
                def on_connected(state_change):
                    connection_ready.set()
                
                def on_disconnected(state_change):
                    logger.warning("Ably client disconnected")
                    connection_ready.clear()
                
                def on_failed(state_change):
                    logger.error(f"Ably client connection failed: {state_change.reason}")
                    connection_ready.set()
                
                self._client.connection.on("connected", on_connected)
                self._client.connection.on("disconnected", on_disconnected)
                self._client.connection.on("failed", on_failed)
                
                if self._client.connection.state == "connected":
                    connection_ready.set()
                else:
                    try:
                        await asyncio.wait_for(connection_ready.wait(), timeout=10.0)
                    except asyncio.TimeoutError:
                        logger.warning("Ably connection timeout, but continuing anyway")
                
                self._initialized = True
                logger.info("Ably client initialized")
            except RuntimeError:
                logger.error("Cannot initialize Ably client: no running event loop")
                raise ConnectionError("Cannot initialize Ably client: no running event loop")
            except Exception as e:
                logger.error(f"Failed to initialize Ably client: {e}", exc_info=True)
                raise ConnectionError(f"Failed to initialize Ably client: {e}") from e

    @property
    def client(self) -> AblyRealtime:
        if self._client is None:
            try:
                loop = asyncio.get_running_loop()
                if not self._initialized:
                    self._client = AblyRealtime(key=self._api_key)
                    self._initialized = True
                    logger.info("Ably client initialized")
            except RuntimeError:
                raise RuntimeError(
                    "Ably client must be initialized within a running event loop. "
                    "Call ensure_initialized() in an async context first."
                )
            except Exception as e:
                logger.error(f"Failed to initialize Ably client: {e}")
                raise ConnectionError(f"Failed to initialize Ably client: {e}") from e
        return self._client

    def is_initialized(self) -> bool:
        return self._initialized and self._client is not None

    async def close_async(self) -> None:
        with self._lock:
            if self._client is not None:
                try:
                    await self._client.close()
                except Exception as e:
                    logger.error(f"Error closing Ably client: {e}")
                finally:
                    self._client = None
                    self._initialized = False
                    logger.info("Ably client closed")

    def close(self) -> None:
        with self._lock:
            if self._client is not None:
                try:
                    loop = None
                    try:
                        loop = asyncio.get_running_loop()
                    except RuntimeError:
                        pass
                    
                    if loop is not None and loop.is_running():
                        asyncio.create_task(self._client.close())
                    else:
                        if loop is None:
                            loop = asyncio.new_event_loop()
                            asyncio.set_event_loop(loop)
                        try:
                            loop.run_until_complete(self._client.close())
                        finally:
                            if loop != asyncio.get_running_loop():
                                loop.close()
                except Exception as e:
                    logger.warning(f"Error closing Ably client (non-critical): {e}")
                finally:
                    self._client = None
                    self._initialized = False
                    logger.info("Ably client closed")

    @classmethod
    def create(cls, api_key: Optional[str] = None) -> "AblyClient":
        import os

        if api_key is None:
            api_key = os.getenv("ABLY_FULL_ACCESS_KEY")
            if not api_key:
                logger.error("ABLY_FULL_ACCESS_KEY environment variable is not set")
                raise ValueError("ABLY_FULL_ACCESS_KEY environment variable is not set")

        return cls(api_key)

