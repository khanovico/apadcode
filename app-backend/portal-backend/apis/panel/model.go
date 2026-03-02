package panel

type EvaluationCriterion struct {
	ID          string  `json:"id"`
	Name        string  `json:"name"`
	Description string  `json:"description,omitempty"`
	Score       float64 `json:"score"`
	Reason      string  `json:"reason"`
}

type EvaluationResponse struct {
	Criteria     []EvaluationCriterion `json:"criteria"`
	Summary      string               `json:"summary"`
	OverallScore float64              `json:"overall_score"`
}

type EvaluationQueuedResponse struct {
	Status string `json:"status"`
}

type RunCodeRequest struct {
	Code      string `json:"code"`
	Language  string `json:"language"`
	ProblemID string `json:"problem_id"`
}

type RunCodeResponse struct {
	Success bool   `json:"success"`
	Output  string `json:"output"`
	Error   string `json:"error,omitempty"`
}

type JoinRequest struct {
	ProblemID string `json:"problem_id"`
}

type JoinProblemSample struct {
	Input  string `json:"input"`
	Output string `json:"output"`
}

type JoinProblem struct {
	ID               string              `json:"id"`
	Title            string              `json:"title"`
	Difficulty       string              `json:"difficulty"`
	TimeLimitMinutes int                 `json:"timeLimitMinutes"`
	Description      string              `json:"description"`
	InputSpec        string              `json:"inputSpec"`
	OutputSpec       string              `json:"outputSpec"`
	Constraints      string              `json:"constraints"`
	Tags             []string            `json:"tags,omitempty"`
	Samples          []JoinProblemSample `json:"samples"`
}

type JoinRoomProblemSummary struct {
	ID               string `json:"id"`
	TimeLimitMinutes int    `json:"timeLimitMinutes"`
}

type JoinRoomMetadata struct {
	JoinProblem
	WorkspaceID      string                   `json:"workspace_id"`
	InviteID         string                   `json:"invite_id"`
	TestID           string                   `json:"test_id"`
	ActiveProblemID  string                   `json:"active_problem_id"`
	Problems         []JoinRoomProblemSummary `json:"problems,omitempty"`
	ScoringCriterias []string                 `json:"scoring_criterias,omitempty"`
}

type RoomActiveProblemMetadata struct {
	JoinProblem
	WorkspaceID      string                   `json:"workspace_id"`
	InviteID         string                   `json:"invite_id"`
	TestID           string                   `json:"test_id"`
	ActiveProblemID  string                   `json:"active_problem_id"`
	Problems         []JoinRoomProblemSummary `json:"problems,omitempty"`
	ScoringCriterias []string                 `json:"scoring_criterias,omitempty"`
}

type UpdateRoomProblemRequest struct {
	ProblemID string `json:"problem_id"`
}

type JoinResponse struct {
	RoomName string `json:"room_name"`
	Token    string `json:"token"`
	URL      string `json:"url"`
}

type SubmitExperienceFeedbackRequest struct {
	Stars   int    `json:"stars"`
	Comment string `json:"comment,omitempty"`
}

type SubmitExperienceFeedbackResponse struct {
	Message    string `json:"message"`
	FeedbackID string `json:"feedback_id"`
}
