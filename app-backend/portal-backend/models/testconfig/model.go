package testconfig

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type TrackOption struct {
	ID   primitive.ObjectID `bson:"id" json:"id"`
	Name string             `bson:"name" json:"name"`
}

type AIVoiceOption struct {
	ID   primitive.ObjectID `bson:"id" json:"id"`
	Name string             `bson:"name" json:"name"`
	URL  string             `bson:"url" json:"url"`
}

type ScoringAgendaOption struct {
	ID          primitive.ObjectID `bson:"id" json:"id"`
	Agenda      string             `bson:"agenda" json:"agenda"`
	Description string             `bson:"description" json:"description"`
}

type ScoringCriteriaOption struct {
	ID          primitive.ObjectID `bson:"id" json:"id"`
	Name        string             `bson:"name" json:"name"`
	Description string             `bson:"description" json:"description"`
}

type TestConfig struct {
	ID              primitive.ObjectID     `bson:"_id,omitempty" json:"id"`
	WorkspaceID     primitive.ObjectID     `bson:"workspaceId" json:"workspaceId"`
	Tracks          []TrackOption           `bson:"tracks" json:"tracks"`
	AIVoices        []AIVoiceOption         `bson:"aiVoices" json:"aiVoices"`
	ScoringAgendas  []ScoringAgendaOption   `bson:"scoringAgendas" json:"scoringAgendas"`
	ScoringCriteria []ScoringCriteriaOption `bson:"scoringCriteria" json:"scoringCriteria"`
	CreatedAt       time.Time              `bson:"createdAt" json:"createdAt"`
	UpdatedAt       time.Time              `bson:"updatedAt" json:"updatedAt"`
}
