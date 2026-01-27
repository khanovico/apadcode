package panel

type EvaluationMetrics struct {
	ProblemUnderstanding       float64 `json:"problem_understanding"` // 0-5
	CodeQuality                float64 `json:"code_quality"`          // 0-5
	Communication              float64 `json:"communication"`         // 0-5
	ProblemSolving             float64 `json:"problem_solving"`       // 0-5
	TechnicalKnowledge         float64 `json:"technical_knowledge"`   // 0-5
	ProblemUnderstandingReason string  `json:"problem_understanding_reason,omitempty"`
	CodeQualityReason          string  `json:"code_quality_reason,omitempty"`
	CommunicationReason        string  `json:"communication_reason,omitempty"`
	ProblemSolvingReason       string  `json:"problem_solving_reason,omitempty"`
	TechnicalKnowledgeReason   string  `json:"technical_knowledge_reason,omitempty"`
}

type EvaluationResponse struct {
	Metrics EvaluationMetrics `json:"metrics"`
	Summary string            `json:"summary"`
}

type RunCodeRequest struct {
	Code     string `json:"code"`
	Language string `json:"language"`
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

type JoinResponse struct {
	RoomName string `json:"room_name"`
	Token    string `json:"token"`
	URL      string `json:"url"`
}
