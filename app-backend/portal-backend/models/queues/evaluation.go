package queues

const EvaluationQueue = "portal.candidate_invites.evaluation"

type EvaluationJob struct {
	InviteID    string `json:"inviteId"`
	WorkspaceID string `json:"workspaceId"`
	RoomName    string `json:"roomName,omitempty"`
}
