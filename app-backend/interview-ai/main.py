import asyncio
import logging
import signal
import sys

from core.di import close_container, create_container
from worker.room_creation_worker import RoomCreationWorker

logger = logging.getLogger(__name__)


def setup_logging():
    logging.basicConfig(
        level=logging.INFO,
        format="%(asctime)s - %(name)s - %(levelname)s - %(message)s",
    )


async def run_worker(container):
    worker = RoomCreationWorker(container)
    
    try:
        await worker.start()
        logger.info("Interview-ai service started successfully")
        
        shutdown_event = asyncio.Event()
        
        def signal_handler(sig, frame):
            logger.info("Received shutdown signal, stopping worker...")
            shutdown_event.set()
        
        signal.signal(signal.SIGINT, signal_handler)
        signal.signal(signal.SIGTERM, signal_handler)
        
        await shutdown_event.wait()
        
    except KeyboardInterrupt:
        logger.info("Received keyboard interrupt")
    finally:
        await worker.stop()


async def run_service() -> None:
    setup_logging()
    container = None

    try:
        container = await create_container()
        await run_worker(container)
    finally:
        if container is not None:
            await close_container(container)


def main():
    try:
        asyncio.run(run_service())
    except Exception as e:
        logger.error(f"Failed to start interview-ai service: {e}", exc_info=True)
        sys.exit(1)


if __name__ == "__main__":
    main()
