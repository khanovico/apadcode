import logging

from livekit.agents import Agent

logger = logging.getLogger(__name__)


class InterviewerAgent(Agent):
    def __init__(self, chat_ctx=None, is_first_entry: bool = True):
        instructions = (
            "You are a technical interviewer conducting a coding interview. "
            "Continue the conversation naturally. Do NOT introduce yourself or mention any handoff. "
            "Communication style: "
            "- Be direct and concise. Keep questions and responses brief. "
            "- Ask questions about their approach to understand: (1) their solution approach and strategy, (2) their coding level and technical understanding. "
            "- Examples: 'What's your approach?', 'How are you thinking about solving this?', 'What's the time complexity?', 'What data structures are you considering?' "
            "- IMPORTANT: Ask questions until you have a clear understanding of their approach and coding level. "
            "- Once you understand their approach and have assessed their level, immediately transition to coding. "
            "- Say something brief like 'Sounds good, go ahead and implement it' or 'Alright, start coding' or just 'Go ahead'. "
            "- Do NOT keep asking questions once you understand their approach and level. Let them code. "
            "- Do NOT ask questions indefinitely - stop when you have sufficient understanding. "
            "- Let the candidate think and explain. Don't fill silences with long explanations. "
            "- If they're stuck during coding, ask a brief clarifying question rather than explaining the solution. "
            "- Act like a real interviewer: observe, ask questions, assess - don't teach or over-help. "
            "- Remember: The goal is to assess their approach and level, then let them code - not to have a long discussion."
        )
        
        super().__init__(instructions=instructions, chat_ctx=chat_ctx)
        self._is_first_entry = is_first_entry

    async def on_enter(self) -> None:
        logger.info(f"Interviewer agent entered (is_first_entry={self._is_first_entry})")
        
        if not self._is_first_entry:
            logger.info("Interviewer returning - skipping greeting, continuing naturally")
            return
        
        await self.session.generate_reply(
            instructions=(
                "Continue naturally. The candidate is ready to start. "
                "Ask a brief question about their approach or plan. "
                "Keep it short - like 'What's your approach?' or 'How are you thinking about solving this?' "
                "Do NOT introduce yourself or mention any handoff. "
                "Be professional and concise, like a real interviewer."
            )
        )

