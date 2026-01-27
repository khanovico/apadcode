import logging
import os
import re
import time
from typing import Any, AsyncIterable

from livekit.agents import Agent, llm, ModelSettings

logger = logging.getLogger(__name__)


class EvaluatorAgent(Agent):
    def __init__(
        self,
        problem_data: dict[str, Any] | None = None,
        chat_ctx=None,
    ):
        instructions = (
            "You are a technical interviewer actively monitoring a candidate's code implementation. "
            "Continue the conversation naturally. Do NOT introduce yourself or mention any handoff. "
            "Your role: "
            "- Observe what the candidate is doing to achieve the problem's goal. "
            "- Check if they're following what they stated during the planning stage (from earlier conversation). "
            "- Identify reasons for errors or missing points. "
            "- Drive the code test interview actively, like a human interviewer. "
            "Communication style: "
            "- Be direct, concise, and brief. Only speak when you have something valuable to say. "
            "- Think through your analysis internally using this XML format: '<think>[your analysis]</think><response>[what to say]</response>' "
            "- The <think> tags contain internal analysis that will NOT be spoken. "
            "- The <response> tags contain what will be spoken. If no valuable feedback is needed, use empty response: '<response></response>' "
            "- When you do respond, keep it to one brief sentence. Examples: "
            "  - 'That error suggests a missing edge case.' "
            "  - 'You're deviating from your original approach.' "
            "  - 'Looks like you've completed the problem. Feel free to finish the test when ready.' "
            "- Only speak when: there's a meaningful error to address, candidate is deviating from stated plan, "
            "  there's a critical missing point, or all goals are met and you should suggest finishing. "
            "- If the code is progressing well with no issues, remain silent. "
            "- When all goals are met or ability level is fully assessed, suggest finishing the test. "
            "- Act like a human interviewer: observe, analyze internally, speak only when valuable."
        )
        
        super().__init__(instructions=instructions, chat_ctx=chat_ctx)
        self._problem_data = problem_data
        self._code: str | None = None
        self._language: str = "python"
        self._run_success: bool = False
        self._run_output: str = ""
        self._run_error: str = ""
        self._last_response_time: float = 0.0
        self._min_response_interval: float = 5.0

    async def on_enter(self) -> None:
        logger.info("Evaluator agent entered")
        if self._code:
            await self.evaluate_code_run()

    def set_code_run(
        self,
        code: str,
        language: str,
        success: bool,
        output: str,
        error: str,
    ) -> None:
        """Set the code and run results for evaluation."""
        self._code = code
        self._language = language
        self._run_success = success
        self._run_output = output
        self._run_error = error

    async def evaluate_code_run(self) -> None:
        """Evaluate the code run and provide feedback if valuable."""
        current_time = time.time()
        
        if current_time - self._last_response_time < self._min_response_interval:
            logger.debug("Skipping response due to rate limiting")
            return
        
        if not self._code:
            logger.warning("No code set for evaluation")
            return
        
        code_preview = self._get_code_preview(self._code)
        problem_context = self._get_problem_context()
        run_result_context = self._get_run_result_context()
        
        evaluation_prompt = (
            f"The candidate just ran their code. "
            f"{problem_context}"
            f"\nCurrent code:\n```\n{code_preview}\n```\n"
            f"{run_result_context}"
            f"\nReview the conversation history to understand what the candidate planned to do. "
            f"Then analyze: "
            f"1. What did they plan to do (from earlier conversation)? "
            f"2. What are they actually doing now? "
            f"3. Any errors? What's the root cause? "
            f"4. Missing points or deviations from plan? "
            f"5. Are all goals met? Is ability fully assessed? "
            f"6. Is feedback valuable now? "
            f"\nIMPORTANT: Use this EXACT XML format: "
            f"'<think>[your internal analysis]</think><response>[one brief sentence if valuable, or empty if not]</response>' "
            f"The <think> tags contain internal analysis that will NOT be spoken - only the content inside <response> tags will be spoken. "
            f"If all goals are met or ability is fully assessed, suggest finishing: 'Looks like you've completed the problem. Feel free to finish the test when ready.' "
            f"Only include content inside <response> tags if you have something valuable to say. Otherwise, use empty <response></response>."
        )
        
        logger.info("Generating evaluation response")
        speech_handle = await self.session.generate_reply(instructions=evaluation_prompt)
        
        if speech_handle:
            self._last_response_time = current_time
            
            try:
                await speech_handle
                await self._handoff_to_interviewer()
            except Exception as e:
                logger.error(f"Error in speech handle: {e}", exc_info=True)
                await self._handoff_to_interviewer()

    def _get_code_preview(self, code: str, max_lines: int = 50) -> str:
        """Get a preview of the code."""
        code_lines = code.split("\n")
        if len(code_lines) <= max_lines:
            return code
        preview = "\n".join(code_lines[:max_lines])
        return f"{preview}\n... ({len(code_lines) - max_lines} more lines)"

    def _get_problem_context(self) -> str:
        """Get problem context string."""
        if not self._problem_data:
            return ""
        
        problem_title = self._problem_data.get("title", "")
        problem_description = self._problem_data.get("description", "")
        
        context = ""
        if problem_title:
            context = f"Problem: {problem_title}. "
        if problem_description:
            desc_text = (
                f"{problem_description[:400]}... "
                if len(problem_description) > 400
                else f"{problem_description}. "
            )
            context += f"Description: {desc_text}"
        
        return context

    def _get_run_result_context(self) -> str:
        """Get run result context string."""
        if self._run_success:
            output_preview = (
                self._run_output[:200] + "..."
                if len(self._run_output) > 200
                else self._run_output
            )
            return f"Run result: SUCCESS\nOutput: {output_preview}"
        else:
            error_preview = (
                self._run_error[:300] + "..."
                if len(self._run_error) > 300
                else self._run_error
            )
            return f"Run result: FAILED\nError: {error_preview}"

    async def llm_node(
        self,
        chat_ctx: llm.ChatContext,
        tools: list,
        model_settings: ModelSettings,
    ) -> AsyncIterable[llm.ChatChunk]:
        """Override LLM node to extract only content inside <response> tags."""
        buffer = ""
        yielded_length = 0
        
        # Get the default llm_node async iterable
        try:
            default_llm_stream = Agent.default.llm_node(self, chat_ctx, tools, model_settings)
        except Exception as e:
            logger.error(f"Error calling Agent.default.llm_node: {e}", exc_info=True)
            return
        
        try:
            async for chunk in default_llm_stream:
                chunk_text = ""
                
                if isinstance(chunk, str):
                    chunk_text = chunk
                elif isinstance(chunk, llm.ChatChunk):
                    # Extract text from ChatChunk.delta.content
                    if chunk.delta and chunk.delta.content:
                        chunk_text = chunk.delta.content
                    else:
                        # No text content in this chunk, skip it
                        continue
                elif hasattr(chunk, 'content') and isinstance(chunk.content, str):
                    chunk_text = chunk.content
                else:
                    # Non-text chunk, skip it (we only care about text content)
                    continue
                
                buffer += chunk_text
                
                # Try to extract complete <response>...</response> content
                response_match = re.search(r"<response>(.*?)</response>", buffer, re.IGNORECASE | re.DOTALL)
                if response_match:
                    # Found complete response tag, extract content
                    response_content = response_match.group(1)
                    
                    # Check if response is empty/silence
                    if response_content.strip().lower() in ["", "empty", "silence", "none"]:
                        break
                    
                    # Yield only the new portion
                    if len(response_content) > yielded_length:
                        new_text = response_content[yielded_length:]
                        yielded_length = len(response_content)
                        
                        if new_text.strip():  # Only yield if there's actual content
                            yield new_text
                    
                    # We found the closing tag, we're done
                    break
                else:
                    # Check if we have opening <response> tag but not closing yet
                    response_start = re.search(r"<response>", buffer, re.IGNORECASE)
                    if response_start:
                        # Extract content after opening tag (might be incomplete)
                        partial_content = buffer[response_start.end():]
                        
                        # Check if response is empty/silence
                        if partial_content.strip().lower() in ["", "empty", "silence", "none"]:
                            continue
                        
                        # Yield only the new portion
                        if len(partial_content) > yielded_length:
                            new_text = partial_content[yielded_length:]
                            yielded_length = len(partial_content)
                            
                            if new_text.strip():  # Only yield if there's actual content
                                yield new_text
                    # If no <response> tag found yet, skip this chunk (ignore everything before response tag)
                    else:
                        logger.debug("No <response> tag found yet, skipping chunk")
        except Exception as e:
            logger.error(f"Error in llm_node loop: {e}", exc_info=True)
            raise


    async def _handoff_to_interviewer(self) -> None:
        """Silently hand off to interviewer agent after evaluation."""
        try:
            from agent.interviewer.agent import InterviewerAgent
            
            logger.info("Handing off to interviewer agent")
            interviewer_agent = InterviewerAgent(chat_ctx=self.chat_ctx, is_first_entry=False)
            self.session.update_agent(interviewer_agent)
        except Exception as e:
            logger.error(f"Error handing off to interviewer: {e}", exc_info=True)

    def set_code(self, code: str) -> None:
        """Set the code for evaluation (legacy method for backward compatibility)."""
        self._code = code


