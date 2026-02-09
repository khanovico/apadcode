from enum import Enum


class GlobalStage(str, Enum):
    """
    High-level interview stage.
    Used to indicate overall interview progress.
    """
    INTRO = "INTRO"
    INTERVIEW = "INTERVIEW"
    WRAP_UP = "WRAP_UP"
    END = "END"


class ProblemStage(str, Enum):
    """
    Stage within a single problem.
    Helps align prompts and evaluation with candidate progress.
    """
    NOT_YET_STARTED = "NOT_YET_STARTED"
    PROBLEM_EXPLANATION = "PROBLEM_EXPLANATION"
    CLARIFICATION = "CLARIFICATION"
    DESIGN = "DESIGN"
    CODING = "CODING"
    DEBUGGING = "DEBUGGING"
    OPTIMIZATION = "OPTIMIZATION"
    FINISHED = "FINISHED"


class IntentLabel(str, Enum):
    """
    Canonical intent labels produced by the classifier.
    These drive action proposals and policy decisions.
    """
    GREET = "GREET"
    ASK_CLARIFY = "ASK_CLARIFY"
    CONFIRM_UNDERSTANDING = "CONFIRM_UNDERSTANDING"
    PROPOSE_APPROACH = "PROPOSE_APPROACH"
    START_CODING = "START_CODING"
    PROGRESS_UPDATE = "PROGRESS_UPDATE"
    STUCK = "STUCK"
    DEBUGGING = "DEBUGGING"
    DONE_CLAIM = "DONE_CLAIM"
    OFF_TOPIC = "OFF_TOPIC"
    UNKNOWN = "UNKNOWN"


class ActionType(str, Enum):
    """
    Actions that the interviewer can take in response to intent.
    Policy may override or gate these actions.
    """
    ASK_CLARIFYING_QUESTION = "ASK_CLARIFYING_QUESTION"
    ASK_FOR_APPROACH_SUMMARY = "ASK_FOR_APPROACH_SUMMARY"
    ASK_COMPLEXITY = "ASK_COMPLEXITY"
    ASK_EDGE_CASES = "ASK_EDGE_CASES"
    PROMPT_TEST_CASES = "PROMPT_TEST_CASES"
    REQUEST_CODE_START = "REQUEST_CODE_START"
    REQUEST_CODE_EXPLANATION = "REQUEST_CODE_EXPLANATION"
    POINT_OUT_ISSUE_HIGH_LEVEL = "POINT_OUT_ISSUE_HIGH_LEVEL"
    NUDGE_LEVEL_1 = "NUDGE_LEVEL_1"
    NUDGE_LEVEL_2 = "NUDGE_LEVEL_2"
    ASK_OPTIMIZATION = "ASK_OPTIMIZATION"
    INTRODUCE_FOLLOWUP_PROBLEM = "INTRODUCE_FOLLOWUP_PROBLEM"
    SWITCH_ACTIVE_PROBLEM = "SWITCH_ACTIVE_PROBLEM"
    MOVE_TO_WRAP_UP = "MOVE_TO_WRAP_UP"
    END_INTERVIEW = "END_INTERVIEW"


class RubricStatus(str, Enum):
    """
    Scoring status for a rubric item.
    Used in evaluation and downstream reporting.
    """
    PENDING = "PENDING"
    PARTIAL = "PARTIAL"
    PASS = "PASS"
    FAIL = "FAIL"
    UNKNOWN = "UNKNOWN"


class SpeakerRole(str, Enum):
    """
    Speaker role for chat turns.
    Distinguishes candidate and agent messages.
    """
    AGENT = "AGENT"
    CANDIDATE = "CANDIDATE"


class AgentState(str, Enum):
    """
    LiveKit agent state for UI updates.
    Mirrors LiveKit AgentSession state values.
    """
    INITIALIZING = "initializing"
    IDLE = "idle"
    LISTENING = "listening"
    THINKING = "thinking"
    SPEAKING = "speaking"


class EventType(str, Enum):
    """
    Wire event types exchanged with transports.
    These values are used in data channel envelopes.
    """
    CANDIDATE_MESSAGE = "candidate_message"
    AGENT_RESPONSE = "agent_response"
    AGENT_STATE = "agent_state"


class InterviewLogAction(str, Enum):
    """
    Action labels stored in interview logs.
    This level shows which kind of action the candidate took at each turn.
    """
    PROBLEM_EXPLANATION = "PROBLEM_EXPLANATION"
    CLARIFICATION = "CLARIFICATION"
    HELP_LEVEL_1 = "HELP_LEVEL_1"
    HELP_LEVEL_2 = "HELP_LEVEL_2"
    HELP_LEVEL_3 = "HELP_LEVEL_3"
    IN_DEPTH = "IN_DEPTH"
