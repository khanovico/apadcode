package workspaces

type createInviteRequest struct {
	Email          string `json:"email"`
	Role           string `json:"role"`
	ExpiresInHours int    `json:"expiresInHours,omitempty"`
}

type createWorkspaceRequest struct {
	Name string `json:"name"`
}

type workspaceMembershipResponse struct {
	WorkspaceID   string `json:"workspaceId"`
	WorkspaceName string `json:"workspaceName"`
	WorkspaceSlug string `json:"workspaceSlug"`
	Role          string `json:"role"`
}

type memberResponse struct {
	ID           string `json:"id"`
	WorkspaceID  string `json:"workspaceId"`
	UserID       string `json:"userId"`
	UserName     string `json:"name"`
	UserEmail    string `json:"email"`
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
