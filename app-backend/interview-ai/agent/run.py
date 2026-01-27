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
    MONGO_CONN_STR (for transcript storage)
    MONGO_DB_NAME (default: "panel")
"""

import asyncio
import json
import logging
import os
from datetime import datetime

from livekit import agents
from livekit.agents import JobContext, WorkerOptions, cli
from livekit.agents.voice import AgentSession
from livekit.plugins import openai, silero

from core.mongo.client import MongoClient
from core.transcript.formatter import TranscriptFormatter
from core.transcript.storage import TranscriptStorage
from agent.greeter.agent import GreeterAgent
from agent.evaluator.agent import EvaluatorAgent

logger = logging.getLogger(__name__)
DEFAULT_VOICE = os.getenv("GREETER_VOICE", "marin")

_transcript_storage: TranscriptStorage | None = None


async def accept_all_jobs(job_request):
    """
    Accept every incoming job. Metadata is ignored for filtering.
    """
    await job_request.accept()


async def save_transcript(ctx: JobContext, session: AgentSession, problem_data: dict | None, final_code: str | None = None, code_language: str | None = None) -> None:
    """Save transcript when room closes."""
    try:
        room_name = ctx.room.name if ctx.room else "unknown"
        
        if not _transcript_storage:
            logger.warning("Transcript storage not initialized, skipping transcript save")
            return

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

        success = _transcript_storage.save_transcript(formatted_transcript, room_name)
        if success:
            logger.info(f"Transcript saved successfully for room: {room_name}")
        else:
            logger.warning(f"Failed to save transcript for room: {room_name}")
    except Exception as e:
        logger.error(f"Error saving transcript: {e}")


async def entrypoint(ctx: JobContext):
    """
    Connect to the room and start with the greeter agent.
    """
    global _transcript_storage
    
    room_name = ctx.room.name if ctx.room else "unknown"
    logger.info(f"Interview worker accepted job for room: {room_name}")

    if not _transcript_storage:
        try:
            mongo_client = MongoClient.create()
            _transcript_storage = TranscriptStorage(mongo_client)
            logger.info("MongoDB connected - transcript storage enabled for this worker")
        except Exception as e:
            logger.warning(f"MongoDB connection failed, transcript storage disabled: {e}")
            _transcript_storage = None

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
    global _transcript_storage

    print("\n" + "=" * 50)
    print("LIVEKIT INTERVIEW STARTER WORKER")
    print("=" * 50)
    print(f"Started: {datetime.utcnow().isoformat()}Z")
    print(f"Voice: {DEFAULT_VOICE}")

    try:
        mongo_client = MongoClient.create()
        _transcript_storage = TranscriptStorage(mongo_client)
        print("MongoDB connected - transcript storage enabled")
    except Exception as e:
        logger.warning(f"MongoDB connection failed, transcript storage disabled: {e}")
        print("MongoDB not connected - transcript storage disabled")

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

