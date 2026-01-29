package queues

const InviteEmailQueue = "portal.invites.email"

type InviteEmailJob struct {
	InviteID    string `json:"inviteId"`
	WorkspaceID string `json:"workspaceId"`
}
