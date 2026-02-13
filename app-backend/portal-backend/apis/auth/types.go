package auth

import "time"

type signupRequest struct {
	Name             string `json:"name"`
	Email            string `json:"email"`
	Password         string `json:"password"`
	VerificationCode string `json:"verificationCode"`
}

type signupVerificationCodeRequest struct {
	Email string `json:"email"`
}

type loginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type acceptInviteRequest struct {
	Token    string `json:"token"`
	Name     string `json:"name"`
	Password string `json:"password"`
}

type inviteInfoResponse struct {
	Email       string     `json:"email"`
	WorkspaceID string     `json:"workspaceId"`
	Workspace   string     `json:"workspaceName,omitempty"`
	Role        string     `json:"role"`
	ExpiresAt   time.Time  `json:"expiresAt"`
	Status      string     `json:"status"`
	AcceptedAt  *time.Time `json:"acceptedAt,omitempty"`
}

type updateUserRequest struct {
	Name      string `json:"name,omitempty"`
	AvatarURL string `json:"avatarUrl,omitempty"`
	Password  string `json:"password,omitempty"`
}

type workspaceMembershipResponse struct {
	WorkspaceID   string `json:"workspaceId"`
	WorkspaceName string `json:"workspaceName"`
	WorkspaceSlug string `json:"workspaceSlug"`
	Role          string `json:"role"`
}
