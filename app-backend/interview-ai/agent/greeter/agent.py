import json
import logging
from typing import Any

from livekit.agents import Agent, RunContext, function_tool

logger = logging.getLogger(__name__)


class GreeterAgent(Agent):
    def __init__(self, problem_data: dict[str, Any] | None = None):
        problem_context = ""
        if problem_data:
            problem_title = problem_data.get("title", "the problem")
            problem_description = problem_data.get("description", "")
            problem_difficulty = problem_data.get("difficulty", "")
            problem_constraints = problem_data.get("constraints", "")
            
            desc_text = (
                f"{problem_description[:500]}... " 
                if len(problem_description) > 500 
                else f"{problem_description}. "
            )
            constraints_text = ""
            if problem_constraints:
                if len(problem_constraints) > 300:
                    constraints_text = f"Constraints: {problem_constraints[:300]}... "
                else:
                    constraints_text = f"Constraints: {problem_constraints}. "
            
            problem_context = (
                f"The problem is titled: {problem_title}. "
                f"Difficulty level: {problem_difficulty}. "
                f"Description: {desc_text}"
                f"{constraints_text}"
            )
        
        instructions = (
            "You are a technical interviewer presenting a coding problem to a candidate. "
            f"{problem_context}"
            "Your communication style: "
            "- Be professional, direct, and concise. Keep responses brief. "
            "- Present the problem clearly without over-explaining. "
            "- Answer clarifying questions about the problem statement only. Do not provide hints or solutions. "
            "- After answering questions, simply ask: 'Ready to start?' or 'Any other questions before you begin?' "
            "- IMPORTANT: When the candidate responds with 'yes', 'yeah', 'sure', 'ready', 'let's start', 'let's do it', or any similar affirmative response, "
            "you MUST immediately call the handoff_to_interviewer tool WITHOUT saying anything else. "
            "- CRITICAL: Do NOT say 'good luck', 'go ahead', 'you can start', 'begin', 'start coding', or any phrase that indicates you're finishing or handing off. "
            "- Do NOT say goodbye, farewell, or any closing phrases. "
            "- Do NOT acknowledge their readiness with words - just silently hand off. "
            "- The handoff must be completely silent and seamless. "
            "- Do not be overly helpful or verbose. Act like a real interviewer who expects the candidate to figure things out."
        )
        
        super().__init__(instructions=instructions)
        self._problem_data = problem_data

    async def on_enter(self) -> None:
        if self._problem_data:
            problem_title = self._problem_data.get("title", "Unknown")
            problem_description = self._problem_data.get("description", "")
            problem_difficulty = self._problem_data.get("difficulty", "")
            problem_constraints = self._problem_data.get("constraints", "")
            
            logger.info(f"Greeter agent entered - problem: {problem_title}")
            
            problem_overview = (
                f"Present the problem professionally and concisely. Say: "
                f"'Here's your problem: {problem_title}. "
                f"Difficulty: {problem_difficulty}. "
                f"And 2~3 sentences of problem summary (not long but detailed enough for good understanding) from this problem description: {problem_description}"
            )
            
            if problem_constraints:
                problem_overview += (
                    f" For the constraints, briefly summarize them in natural language to help the candidate understand "
                    f"the overall constraints of the problem. Here are the constraints: {problem_constraints}"
                )
            
            problem_overview += (
                "' "
                "Use the exact problem details (title, difficulty, description) as provided. If the description is too long, summarize it in 2~3 sentences (not long but detailed enough for good understanding) from problem description"
                "However, for constraints, provide a brief natural language summary rather than reading them verbatim. "
                "After presenting the problem, briefly ask if they have any questions about the problem statement. (This is *MUST*)"
                "Keep it short and professional - like a real interviewer would."
            )
            
            await self.session.generate_reply(instructions=problem_overview)
        else:
            logger.info("Greeter agent entered - no problem data")
            await self.session.generate_reply(
                instructions="Briefly welcome the candidate and present the interview problem. Keep it professional and concise."
            )

    @function_tool()
    async def handoff_to_interviewer(self, context: RunContext) -> tuple[Any, str]:
        """
        Transfer control to the interviewer agent when the candidate confirms they are ready to start implementation.
        Call this tool immediately when the candidate says yes, yeah, sure, ready, let's start, or any similar affirmative response
        to the question about starting implementation.
        """
        logger.info("Handing off to interviewer agent")
        from agent.interviewer.agent import InterviewerAgent
        
        return InterviewerAgent(chat_ctx=self.chat_ctx, is_first_entry=True), ""
