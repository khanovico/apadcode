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
	ID                 primitive.ObjectID        `json:"id" swaggertype:"string"`
	WorkspaceID        primitive.ObjectID        `json:"workspaceId" swaggertype:"string"`
	MaxProblemsPerTest int                       `json:"maxProblemsPerTest"`
	MaxCriteriaPerTest int                       `json:"maxCriteriaPerTest"`
	Tracks             []trackOptionResponse     `json:"tracks"`
	AIVoices           []aiVoiceResponse         `json:"aiVoices"`
	ScoringAgendas     []scoringAgendaResponse   `json:"scoringAgendas"`
	ScoringCriteria    []scoringCriteriaResponse `json:"scoringCriteria"`
	UpdatedAtUnix      int64                     `json:"updatedAt"`
	CreatedAtUnix      int64                     `json:"createdAt"`
}

type testRequest struct {
	Name                   string   `json:"name"`
	Description            string   `json:"description,omitempty"`
	Tags                   []string `json:"tags,omitempty"`
	Track                  string   `json:"track"`
	ProblemIDs             []string `json:"problemIds"`
	AIVoice                string   `json:"aiVoice,omitempty"`
	Instructions           string   `json:"instructions,omitempty"`
	ScoringAgenda          string   `json:"scoringAgenda,omitempty"`
	ScoringCriteria        []string `json:"scoringCriteria,omitempty"`
	AllowInterviewerResult *bool    `json:"allowInterviewerResults,omitempty"`
	Status                 string   `json:"status,omitempty"`
}

type testResponse struct {
	ID                     primitive.ObjectID   `json:"id" swaggertype:"string"`
	WorkspaceID            primitive.ObjectID   `json:"workspaceId" swaggertype:"string"`
	Name                   string               `json:"name"`
	Description            string               `json:"description,omitempty"`
	Tags                   []string             `json:"tags,omitempty"`
	Track                  primitive.ObjectID   `json:"track" swaggertype:"string"`
	ProblemIDs             []primitive.ObjectID `json:"problemIds,omitempty" swaggertype:"string"`
	AIVoice                primitive.ObjectID   `json:"aiVoice,omitempty" swaggertype:"string"`
	Instructions           string               `json:"instructions,omitempty"`
	ScoringAgenda          primitive.ObjectID   `json:"scoringAgenda,omitempty" swaggertype:"string"`
	ScoringCriteria        []primitive.ObjectID `json:"scoringCriteria,omitempty" swaggertype:"string"`
	AllowInterviewerResult bool                 `json:"allowInterviewerResults"`
	Status                 string               `json:"status"`
	UpdatedAtUnix          int64                `json:"updatedAt"`
	CreatedAtUnix          int64                `json:"createdAt"`
}

type paginatedTestsResponse struct {
	Items      []testResponse `json:"items"`
	Page       int64          `json:"page"`
	PageSize   int64          `json:"pageSize"`
	Total      int64          `json:"total"`
	TotalPages int64          `json:"totalPages"`
}

type deletionGuardResponse struct {
	CanDelete         bool   `json:"canDelete"`
	PendingCandidates int64  `json:"pendingCandidates"`
	Message           string `json:"message,omitempty"`
}
