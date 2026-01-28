import logging
import os
from typing import Optional

from pymongo import MongoClient as PyMongoClient
from pymongo.database import Database
from pymongo.errors import ConnectionFailure, ServerSelectionTimeoutError


logger = logging.getLogger(__name__)


class MongoClient:
    def __init__(self, connection_string: Optional[str] = None, database_name: Optional[str] = None):
        self._connection_string = connection_string or os.getenv("MONGO_CONN_STR")
        # Force the portal DB for all interview transcripts.
        # This prevents accidental environment drift (e.g., "panel" vs "portal") from breaking evaluation.
        self._database_name = database_name or "portal"
        self._client: Optional[PyMongoClient] = None
        self._database: Optional[Database] = None

        if not self._connection_string:
            raise ValueError("MONGO_CONN_STR environment variable is not set")

    def connect(self) -> None:
        """Connect to MongoDB."""
        try:
            self._client = PyMongoClient(
                self._connection_string,
                serverSelectionTimeoutMS=5000,
            )
            self._client.admin.command("ping")
            self._database = self._client[self._database_name]
            logger.info(f"MongoDB connected successfully to database: {self._database_name}")
        except (ConnectionFailure, ServerSelectionTimeoutError) as e:
            logger.error(f"Failed to connect to MongoDB: {e}")
            raise ConnectionError(f"Failed to connect to MongoDB: {e}") from e

    @property
    def database(self) -> Database:
        """Get the database instance."""
        if self._database is None:
            raise ConnectionError("MongoDB database is not initialized. Call connect() first.")
        return self._database

    def is_connected(self) -> bool:
        """Check if MongoDB is connected."""
        if self._client is None:
            return False
        try:
            self._client.admin.command("ping")
            return True
        except Exception:
            return False

    def close(self) -> None:
        """Close MongoDB connection."""
        if self._client:
            self._client.close()
            self._client = None
            self._database = None
            logger.info("MongoDB connection closed")

    @classmethod
    def create(cls, connection_string: Optional[str] = None, database_name: Optional[str] = None) -> "MongoClient":
        """Create and connect a MongoDB client."""
        client = cls(connection_string, database_name)
        client.connect()
        return client
