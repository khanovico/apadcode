import logging
from datetime import datetime
from typing import Any

logger = logging.getLogger(__name__)


class TranscriptFormatter:
    """Formats LiveKit session history into a clean, structured transcript."""

    @staticmethod
    def format_transcript(session_history: Any, room_name: str, problem_data: dict[str, Any] | None = None) -> dict[str, Any]:
        """
        Format session history into a clean transcript structure.
        
        Args:
            session_history: LiveKit session history object
            room_name: Name of the room
            problem_data: Optional problem metadata
            
        Returns:
            Formatted transcript dictionary
        """
        try:
            history_dict = session_history.to_dict() if hasattr(session_history, "to_dict") else {}
            
            formatted_transcript = {
                "room_name": room_name,
                "timestamp": datetime.utcnow().isoformat() + "Z",
                "problem": problem_data or {},
                "conversation": [],
                "summary": {
                    "total_turns": 0,
                    "agent_turns": 0,
                    "user_turns": 0,
                },
            }

            items = history_dict.get("items", [])
            
            for item in items:
                item_type = item.get("type", "")
                role = item.get("role", "")
                content = item.get("content", "")
                timestamp = item.get("timestamp", "")
                
                if not content:
                    continue

                if isinstance(content, list):
                    content = " ".join(str(c) for c in content if c)
                elif not isinstance(content, str):
                    content = str(content)
                
                content = content.strip() if isinstance(content, str) else ""

                if not content:
                    continue

                turn = {
                    "role": role,
                    "speaker": "Agent" if role == "assistant" else "Interviewee",
                    "content": content,
                    "timestamp": timestamp,
                }

                formatted_transcript["conversation"].append(turn)
                
                if role == "assistant":
                    formatted_transcript["summary"]["agent_turns"] += 1
                elif role == "user":
                    formatted_transcript["summary"]["user_turns"] += 1

            formatted_transcript["summary"]["total_turns"] = len(formatted_transcript["conversation"])
            
            formatted_transcript["text_format"] = TranscriptFormatter._format_as_text(formatted_transcript["conversation"])
            
            return formatted_transcript
        except Exception as e:
            logger.error(f"Failed to format transcript: {e}")
            return {
                "room_name": room_name,
                "timestamp": datetime.utcnow().isoformat() + "Z",
                "error": str(e),
                "conversation": [],
            }

    @staticmethod
    def _format_as_text(conversation: list[dict[str, Any]]) -> str:
        """Format conversation as readable text."""
        lines = []
        for turn in conversation:
            speaker = turn.get("speaker", "Unknown")
            content = turn.get("content", "")
            timestamp = turn.get("timestamp", "")
            
            if timestamp:
                time_str = datetime.fromisoformat(timestamp.replace("Z", "+00:00")).strftime("%H:%M:%S")
                lines.append(f"[{time_str}] {speaker}: {content}")
            else:
                lines.append(f"{speaker}: {content}")
        
        return "\n".join(lines)

