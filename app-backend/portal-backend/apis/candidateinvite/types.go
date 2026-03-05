package candidateinvite

import "go.mongodb.org/mongo-driver/bson/primitive"

type createCandidateInvitesRequest struct {
	Emails []string `json:"emails"`
}

type candidateInviteResponse struct {
	ID             primitive.ObjectID     `json:"id" swaggertype:"string"`
	WorkspaceID    primitive.ObjectID     `json:"workspaceId" swaggertype:"string"`
	TestID         primitive.ObjectID     `json:"testId" swaggertype:"string"`
	CandidateEmail string                 `json:"candidateEmail"`
	InviteCode     string                 `json:"inviteCode"`
	Status         string                 `json:"status"`
	Result         map[string]interface{} `json:"result,omitempty"`
	Transcript     string                 `json:"transcript,omitempty"`
	CreatedAtUnix  int64                  `json:"createdAt"`
	UpdatedAtUnix  int64                  `json:"updatedAt"`
}

type createCandidateInvitesResponse struct {
	Invites []candidateInviteResponse `json:"invites"`
	Created int                       `json:"created"`
	Failed  int                       `json:"failed"`
}

type paginatedCandidateInvitesResponse struct {
	Items      []candidateInviteResponse `json:"items"`
	Page       int64                     `json:"page"`
	PageSize   int64                     `json:"pageSize"`
	Total      int64                     `json:"total"`
	TotalPages int64                     `json:"totalPages"`
}

type candidateInviteLookupResponse struct {
	InviteID       string `json:"inviteId"`
	TestID         string `json:"testId"`
	TestName       string `json:"testName"`
	CandidateEmail string `json:"candidateEmail"`
	Status         string `json:"status"`
}

type candidateInviteJoinRequest struct {
	Name string `json:"name"`
}

type candidateInviteJoinResponse struct {
	Token          string `json:"token"`
	InviteID       string `json:"inviteId"`
	TestID         string `json:"testId"`
	TestName       string `json:"testName"`
	CandidateEmail string `json:"candidateEmail"`
	CandidateName  string `json:"candidateName"`
}

type candidateInviteSessionResponse struct {
	InviteID       string `json:"inviteId"`
	TestID         string `json:"testId"`
	TestName       string `json:"testName"`
	CandidateEmail string `json:"candidateEmail"`
	CandidateName  string `json:"candidateName"`
}

type candidateInviteTestProblem struct {
	ID               string `json:"id"`
	Title            string `json:"title"`
	Difficulty       string `json:"difficulty"`
	TimeLimitMinutes int    `json:"timeLimitMinutes"`
}

type candidateInviteTestResponse struct {
	TestID                  string                       `json:"testId"`
	TestName                string                       `json:"testName"`
	Problems                []candidateInviteTestProblem `json:"problems"`
	AllowInterviewerResults bool                         `json:"allowInterviewerResults"`
}

type candidateInviteProblemSample struct {
	Input  string `json:"input"`
	Output string `json:"output"`
}

type candidateInviteProblemResponse struct {
	ID               string                           `json:"id"`
	Title            string                           `json:"title"`
	Difficulty       string                           `json:"difficulty"`
	TimeLimitMinutes int                              `json:"timeLimitMinutes"`
	Description      string                           `json:"description"`
	InputSpec        string                           `json:"inputSpec"`
	OutputSpec       string                           `json:"outputSpec"`
	Constraints      string                           `json:"constraints"`
	Tags             []string                         `json:"tags,omitempty"`
	Languages        []candidateInviteProblemLanguage `json:"languages,omitempty"`
	Samples          []candidateInviteProblemSample   `json:"samples"`
}

type candidateInviteProblemLanguage struct {
	Language string `json:"language"`
	Code     string `json:"code"`
}

type candidateInviteInterviewProcessResponse struct {
	ID                  primitive.ObjectID                  `json:"id" swaggertype:"string"`
	WorkspaceID         primitive.ObjectID                  `json:"workspaceId" swaggertype:"string"`
	TestID              primitive.ObjectID                  `json:"testId" swaggertype:"string"`
	CandidateEmail      string                              `json:"candidateEmail"`
	Status              string                              `json:"status"`
	ProblemLogs         []candidateInviteProcessProblemLog  `json:"problemLogs"`
	CriteriaEvaluations []candidateInviteCriteriaEvaluation `json:"criteriaEvaluations"`
	ChatHistory         []candidateInviteProcessChatTurn    `json:"chatHistory"`
}

type candidateInviteProcessProblemLog struct {
	ProblemID        string                              `json:"problemId"`
	LogID            string                              `json:"logId"`
	Speaker          string                              `json:"speaker,omitempty"`
	Text             string                              `json:"text,omitempty"`
	TimeFromBegining int                                 `json:"timeFromBegining"`
	ReasoningLog     *candidateInviteProcessReasoningLog `json:"reasoningLog,omitempty"`
	TimestampUTC     string                              `json:"timestampUtc,omitempty"`
	Reasoning        string                              `json:"reasoning,omitempty"`
	Action           string                              `json:"action,omitempty"`
	ToolCalls        []candidateInviteProcessToolCall    `json:"toolCalls,omitempty"`
}

type candidateInviteProcessReasoningLog struct {
	Reasoning string `json:"reasoning"`
	Action    string `json:"action"`
}

type candidateInviteProcessToolCall struct {
	Name      string                 `json:"name"`
	Arguments map[string]interface{} `json:"arguments"`
}

type candidateInviteCriteriaEvaluation struct {
	CriterionKey string  `json:"criterionKey"`
	ReferenceLog string  `json:"referenceLog,omitempty"`
	Score        float64 `json:"score"`
	Reason       string  `json:"reason,omitempty"`
}

type candidateInviteProcessChatTurn struct {
	Speaker      string `json:"speaker"`
	Text         string `json:"text"`
	TimestampUTC string `json:"timestampUtc,omitempty"`
}
