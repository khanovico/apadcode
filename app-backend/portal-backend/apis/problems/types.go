package problems

type problemRequest struct {
	Title       string                   `json:"title"`
	Difficulty  string                   `json:"difficulty"`
	Tags        []string                 `json:"tags"`
	TimeLimit   int                      `json:"timeLimitMinutes"`
	Status      string                   `json:"status,omitempty"`
	Description string                   `json:"description"`
	InputSpec   string                   `json:"inputSpec"`
	OutputSpec  string                   `json:"outputSpec"`
	Constraints string                   `json:"constraints"`
	Samples     []map[string]string      `json:"samples"`
	Languages   []problemLanguageRequest `json:"languages,omitempty"`
}

type problemLanguageRequest struct {
	Language string `json:"language"`
	Code     string `json:"code"`
}

type problemResponse struct {
	ID            string                    `json:"id"`
	WorkspaceID   string                    `json:"workspaceId"`
	ParentID      string                    `json:"parentId,omitempty"`
	Title         string                    `json:"title"`
	Status        string                    `json:"status"`
	Version       int                       `json:"version"`
	Difficulty    string                    `json:"difficulty"`
	Tags          []string                  `json:"tags"`
	TimeLimit     int                       `json:"timeLimitMinutes"`
	Description   string                    `json:"description"`
	InputSpec     string                    `json:"inputSpec"`
	OutputSpec    string                    `json:"outputSpec"`
	Constraints   string                    `json:"constraints"`
	Samples       []map[string]string       `json:"samples"`
	Languages     []problemLanguageResponse `json:"languages,omitempty"`
	UpdatedAtUnix int64                     `json:"updatedAt"`
	CreatedAtUnix int64                     `json:"createdAt"`
}

type problemLanguageResponse struct {
	Language string `json:"language"`
	Code     string `json:"code"`
}

type paginatedProblemsResponse struct {
	Items      []problemResponse `json:"items"`
	Page       int64             `json:"page"`
	PageSize   int64             `json:"pageSize"`
	Total      int64             `json:"total"`
	TotalPages int64             `json:"totalPages"`
}

type deletionGuardResponse struct {
	CanDelete         bool   `json:"canDelete"`
	PendingCandidates int64  `json:"pendingCandidates"`
	Message           string `json:"message,omitempty"`
}
