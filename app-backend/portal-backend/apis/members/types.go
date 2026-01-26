package members

type memberResponse struct {
	ID           string `json:"id"`
	WorkspaceID  string `json:"workspaceId"`
	UserID       string `json:"userId"`
	UserName     string `json:"name"`
	UserEmail    string `json:"email"`
	AvatarURL    string `json:"avatarUrl,omitempty"`
	UserStatus   string `json:"status"`
	Role         string `json:"role"`
	JoinedAtUnix int64  `json:"joinedAt"`
}

type paginatedMembersResponse struct {
	Items      []memberResponse `json:"items"`
	Page       int64            `json:"page"`
	PageSize   int64            `json:"pageSize"`
	Total      int64            `json:"total"`
	TotalPages int64            `json:"totalPages"`
}
