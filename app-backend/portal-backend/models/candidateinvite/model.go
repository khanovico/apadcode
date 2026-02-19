package candidateinvite

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

const (
	StatusPending    = "pending"
	StatusQueued     = "queued"
	StatusSent       = "sent"
	StatusInProgress = "in_progress"
	StatusEvaluating = "evaluating"
	StatusFinished   = "finished"
	StatusFailed     = "failed"
	StatusCancelled  = "cancelled"
)

const (
	EvaluationStatusQueued    = "queued"
	EvaluationStatusRunning   = "running"
	EvaluationStatusSucceeded = "succeeded"
	EvaluationStatusFailed    = "failed"
)

type CandidateInvite struct {
	ID                      primitive.ObjectID       `bson:"_id,omitempty" json:"id"`
	WorkspaceID             primitive.ObjectID       `bson:"workspaceId" json:"workspaceId"`
	TestID                  primitive.ObjectID       `bson:"testId" json:"testId"`
	CandidateEmail          string                   `bson:"candidateEmail" json:"candidateEmail"`
	InviteCode              string                   `bson:"inviteCode" json:"inviteCode"`
	Status                  string                   `bson:"status" json:"status"`
	AllowInterviewerResults *bool                    `bson:"allowInterviewerResults,omitempty" json:"allowInterviewerResults,omitempty"`
	Result                  map[string]interface{}   `bson:"result,omitempty" json:"result,omitempty"`
	Transcript              string                   `bson:"transcript,omitempty" json:"transcript,omitempty"`
	InterviewState          map[string]interface{}   `bson:"interviewState,omitempty" json:"interviewState,omitempty"`
	ChatHistory             []map[string]interface{} `bson:"chatHistory,omitempty" json:"chatHistory,omitempty"`
	RoomName                string                   `bson:"roomName,omitempty" json:"roomName,omitempty"`
	EvaluationStatus        string                   `bson:"evaluationStatus,omitempty" json:"evaluationStatus,omitempty"`
	EvaluationRoomName      string                   `bson:"evaluationRoomName,omitempty" json:"evaluationRoomName,omitempty"`
	EvaluationStartedAt     *time.Time               `bson:"evaluationStartedAt,omitempty" json:"evaluationStartedAt,omitempty"`
	InterviewStartedAt      *time.Time               `bson:"interviewStartedAt,omitempty" json:"interviewStartedAt,omitempty"`
	CreatedBy               primitive.ObjectID       `bson:"createdBy" json:"createdBy"`
	CreatedAt               time.Time                `bson:"createdAt" json:"createdAt"`
	UpdatedAt               time.Time                `bson:"updatedAt" json:"updatedAt"`
}
