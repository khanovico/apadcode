package queues

const CandidateInviteEmailQueue = "portal.candidate_invites.email"

type CandidateInviteEmailJob struct {
	InviteID    string `json:"inviteId"`
	WorkspaceID string `json:"workspaceId"`
}
