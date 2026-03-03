package candidatefeedback

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type CandidateExperienceFeedback struct {
	ID                primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	WorkspaceID       primitive.ObjectID `bson:"workspaceId" json:"workspaceId"`
	CandidateInviteID primitive.ObjectID `bson:"candidateInviteId" json:"candidateInviteId"`
	FromName          string             `bson:"fromName,omitempty" json:"fromName,omitempty"`
	FromEmail         string             `bson:"fromEmail" json:"fromEmail"`
	Stars             int                `bson:"stars" json:"stars"`
	Comment           string             `bson:"comment,omitempty" json:"comment,omitempty"`
	CreatedAt         time.Time          `bson:"createdAt" json:"createdAt"`
	UpdatedAt         time.Time          `bson:"updatedAt" json:"updatedAt"`
}

