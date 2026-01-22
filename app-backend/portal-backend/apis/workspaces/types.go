package workspaces

type createWorkspaceRequest struct {
	Name string `json:"name"`
}

type workspaceMembershipResponse struct {
	WorkspaceID   string `json:"workspaceId"`
	WorkspaceName string `json:"workspaceName"`
	WorkspaceSlug string `json:"workspaceSlug"`
	Role          string `json:"role"`
}
