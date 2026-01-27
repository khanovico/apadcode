import logging
from datetime import datetime
from typing import Any, Optional

from pymongo.errors import PyMongoError

from ..mongo.client import MongoClient

logger = logging.getLogger(__name__)


class TranscriptStorage:
    """Handles storage of interview transcripts to MongoDB."""

    COLLECTION_NAME = "transcripts"

    def __init__(self, mongo_client: MongoClient):
        self._mongo_client = mongo_client

    def save_transcript(self, transcript: dict[str, Any], room_name: str) -> bool:
        """
        Save transcript to MongoDB.
        
        Args:
            transcript: Formatted transcript dictionary
            room_name: Room name for identification
            
        Returns:
            True if saved successfully, False otherwise
        """
        try:
            if not self._mongo_client.is_connected():
                logger.warning("MongoDB not connected, skipping transcript save")
                return False

            database = self._mongo_client.database
            collection = database[self.COLLECTION_NAME]

            document = {
                **transcript,
                "room_name": room_name,
                "saved_at": datetime.utcnow(),
            }

            result = collection.insert_one(document)
            logger.info(f"Transcript saved successfully for room {room_name} with ID: {result.inserted_id}")
            return True
        except PyMongoError as e:
            logger.error(f"Failed to save transcript to MongoDB: {e}")
            return False
        except Exception as e:
            logger.error(f"Unexpected error saving transcript: {e}")
            return False

    def get_transcript(self, room_name: str) -> Optional[dict[str, Any]]:
        """
        Retrieve transcript by room name.
        
        Args:
            room_name: Room name to search for
            
        Returns:
            Transcript document or None if not found
        """
        try:
            if not self._mongo_client.is_connected():
                logger.warning("MongoDB not connected, cannot retrieve transcript")
                return None

            database = self._mongo_client.database
            collection = database[self.COLLECTION_NAME]

            transcript = collection.find_one(
                {"room_name": room_name},
                sort=[("saved_at", -1)]
            )

            if transcript:
                transcript.pop("_id", None)
                return transcript
            return None
        except PyMongoError as e:
            logger.error(f"Failed to retrieve transcript from MongoDB: {e}")
            return None

