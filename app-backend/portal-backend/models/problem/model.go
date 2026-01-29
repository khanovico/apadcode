package problem

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

const (
	StatusDraft     = "draft"
	StatusPublished = "published"
)

type Sample struct {
	Input  string `bson:"input" json:"input"`
	Output string `bson:"output" json:"output"`
}

type ProblemLanguage struct {
	Language string `bson:"language" json:"language"`
	Code     string `bson:"code" json:"code"`
}

type Problem struct {
	ID          primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	WorkspaceID primitive.ObjectID `bson:"workspaceId" json:"workspaceId"`
	ParentID    *primitive.ObjectID `bson:"parentId,omitempty" json:"parentId,omitempty"`
	Title       string             `bson:"title" json:"title"`
	Status      string             `bson:"status" json:"status"`
	Version     int                `bson:"version" json:"version"`
	Difficulty  string             `bson:"difficulty" json:"difficulty"`
	Tags        []string           `bson:"tags" json:"tags"`
	TimeLimit   int                `bson:"timeLimitMinutes" json:"timeLimitMinutes"`
	Description string             `bson:"description" json:"description"`
	InputSpec   string             `bson:"inputSpec" json:"inputSpec"`
	OutputSpec  string             `bson:"outputSpec" json:"outputSpec"`
	Constraints string             `bson:"constraints" json:"constraints"`
	Samples     []Sample           `bson:"samples" json:"samples"`
	Languages   []ProblemLanguage  `bson:"languages,omitempty" json:"languages,omitempty"`
	CreatedBy   primitive.ObjectID `bson:"createdBy" json:"createdBy"`
	CreatedAt   time.Time          `bson:"createdAt" json:"createdAt"`
	UpdatedAt   time.Time          `bson:"updatedAt" json:"updatedAt"`
}
