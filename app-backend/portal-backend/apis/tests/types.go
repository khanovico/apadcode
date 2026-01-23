package tests

import "go.mongodb.org/mongo-driver/bson/primitive"

type trackOptionRequest struct {
	ID   primitive.ObjectID `json:"id,omitempty" swaggertype:"string"`
	Name string             `json:"name"`
}

type aiVoiceRequest struct {
	ID   primitive.ObjectID `json:"id,omitempty" swaggertype:"string"`
	Name string             `json:"name"`
	URL  string             `json:"url"`
}

type scoringAgendaRequest struct {
	ID          primitive.ObjectID `json:"id,omitempty" swaggertype:"string"`
	Agenda      string             `json:"agenda"`
	Description string             `json:"description"`
}

type scoringCriteriaRequest struct {
	ID          primitive.ObjectID `json:"id,omitempty" swaggertype:"string"`
	Name        string             `json:"name"`
	Description string             `json:"description"`
}

type testConfigRequest struct {
	Tracks          []trackOptionRequest     `json:"tracks"`
	AIVoices        []aiVoiceRequest         `json:"aiVoices"`
	ScoringAgendas  []scoringAgendaRequest   `json:"scoringAgendas"`
	ScoringCriteria []scoringCriteriaRequest `json:"scoringCriteria"`
}

type trackOptionResponse struct {
	ID   primitive.ObjectID `json:"id" swaggertype:"string"`
	Name string             `json:"name"`
}

type aiVoiceResponse struct {
	ID   primitive.ObjectID `json:"id" swaggertype:"string"`
	Name string             `json:"name"`
	URL  string             `json:"url"`
}

type scoringAgendaResponse struct {
	ID          primitive.ObjectID `json:"id" swaggertype:"string"`
	Agenda      string             `json:"agenda"`
	Description string             `json:"description"`
}

type scoringCriteriaResponse struct {
	ID          primitive.ObjectID `json:"id" swaggertype:"string"`
	Name        string             `json:"name"`
	Description string             `json:"description"`
}

type testConfigResponse struct {
	ID              primitive.ObjectID       `json:"id" swaggertype:"string"`
	WorkspaceID     primitive.ObjectID       `json:"workspaceId" swaggertype:"string"`
	Tracks          []trackOptionResponse     `json:"tracks"`
	AIVoices        []aiVoiceResponse         `json:"aiVoices"`
	ScoringAgendas  []scoringAgendaResponse   `json:"scoringAgendas"`
	ScoringCriteria []scoringCriteriaResponse `json:"scoringCriteria"`
	UpdatedAtUnix   int64                     `json:"updatedAt"`
	CreatedAtUnix   int64                     `json:"createdAt"`
}
