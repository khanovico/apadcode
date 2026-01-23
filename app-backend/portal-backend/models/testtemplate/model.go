package testtemplate

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

const (
	StatusDraft  = "draft"
	StatusActive = "active"
)

type TestTemplate struct {
	ID                     primitive.ObjectID   `bson:"_id,omitempty" json:"id"`
	WorkspaceID            primitive.ObjectID   `bson:"workspaceId" json:"workspaceId"`
	Name                   string               `bson:"name" json:"name"`
	Description            string               `bson:"description,omitempty" json:"description,omitempty"`
	Tags                   []string             `bson:"tags,omitempty" json:"tags,omitempty"`
	TrackID                primitive.ObjectID   `bson:"trackId,omitempty" json:"trackId,omitempty"`
	ProblemCount           int                  `bson:"problemCount" json:"problemCount"`
	DurationMinutes        int                  `bson:"durationMinutes" json:"durationMinutes"`
	AIVoiceID              primitive.ObjectID   `bson:"aiVoiceId,omitempty" json:"aiVoiceId,omitempty"`
	Instructions           string               `bson:"instructions,omitempty" json:"instructions,omitempty"`
	ScoringAgendaID        primitive.ObjectID   `bson:"scoringAgendaId,omitempty" json:"scoringAgendaId,omitempty"`
	ScoringCriteriaIDs     []primitive.ObjectID `bson:"scoringCriteriaIds,omitempty" json:"scoringCriteriaIds,omitempty"`
	AllowInterviewerResult bool                 `bson:"allowInterviewerResults" json:"allowInterviewerResults"`
	Status                 string               `bson:"status" json:"status"`
	CreatedAt              time.Time            `bson:"createdAt" json:"createdAt"`
	UpdatedAt              time.Time            `bson:"updatedAt" json:"updatedAt"`
}
