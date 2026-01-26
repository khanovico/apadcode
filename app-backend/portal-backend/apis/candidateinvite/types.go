package candidateinvite

import "go.mongodb.org/mongo-driver/bson/primitive"

type createCandidateInvitesRequest struct {
	Emails []string `json:"emails"`
}

type candidateInviteResponse struct {
	ID             primitive.ObjectID `json:"id" swaggertype:"string"`
	WorkspaceID    primitive.ObjectID `json:"workspaceId" swaggertype:"string"`
	TestID         primitive.ObjectID `json:"testId" swaggertype:"string"`
	CandidateEmail string             `json:"candidateEmail"`
	InviteCode     string             `json:"inviteCode"`
	Status         string             `json:"status"`
	CreatedAtUnix  int64              `json:"createdAt"`
	UpdatedAtUnix  int64              `json:"updatedAt"`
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
