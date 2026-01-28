package candidateinvite

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

const (
	StatusPending   = "pending"
	StatusSent      = "sent"
	StatusInProgress = "in_progress"
	StatusFinished  = "finished"
	StatusFailed    = "failed"
	StatusCancelled = "cancelled"
)

type CandidateInvite struct {
	ID             primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	WorkspaceID    primitive.ObjectID `bson:"workspaceId" json:"workspaceId"`
	TestID         primitive.ObjectID `bson:"testId" json:"testId"`
	CandidateEmail string             `bson:"candidateEmail" json:"candidateEmail"`
	InviteCode     string             `bson:"inviteCode" json:"inviteCode"`
	Status         string             `bson:"status" json:"status"`
	Result         map[string]interface{} `bson:"result,omitempty" json:"result,omitempty"`
	Transcript     string             `bson:"transcript,omitempty" json:"transcript,omitempty"`
	CreatedBy      primitive.ObjectID `bson:"createdBy" json:"createdBy"`
	CreatedAt      time.Time          `bson:"createdAt" json:"createdAt"`
	UpdatedAt      time.Time          `bson:"updatedAt" json:"updatedAt"`
}
