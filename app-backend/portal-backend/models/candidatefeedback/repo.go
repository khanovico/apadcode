package candidatefeedback

import (
	"context"
	"errors"
	"strings"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	mongodriver "go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"

	dbmongo "github.com/apadlab/portal-backend/pkg/mongo"
)

const collection = "candidate_experience_feedbacks"

func EnsureIndexes(ctx context.Context) error {
	coll := dbmongo.GetDatabase().Collection(collection)
	_, err := coll.Indexes().CreateMany(ctx, []mongodriver.IndexModel{
		{
			Keys:    bson.D{{Key: "workspaceId", Value: 1}, {Key: "candidateInviteId", Value: 1}},
			Options: options.Index().SetUnique(true),
		},
		{
			Keys: bson.D{{Key: "workspaceId", Value: 1}, {Key: "createdAt", Value: -1}},
		},
	})
	return err
}

type UpsertInput struct {
	WorkspaceID       primitive.ObjectID
	CandidateInviteID primitive.ObjectID
	FromName          string
	FromEmail         string
	Stars             int
	Comment           string
}

func UpsertByInvite(ctx context.Context, input UpsertInput) (*CandidateExperienceFeedback, error) {
	if input.Stars < 1 || input.Stars > 5 {
		return nil, errors.New("stars must be between 1 and 5")
	}

	now := time.Now().UTC()
	filter := bson.M{
		"workspaceId":       input.WorkspaceID,
		"candidateInviteId": input.CandidateInviteID,
	}
	update := bson.M{
		"$set": bson.M{
			"fromName":   strings.TrimSpace(input.FromName),
			"fromEmail":  strings.TrimSpace(input.FromEmail),
			"stars":      input.Stars,
			"comment":    strings.TrimSpace(input.Comment),
			"updatedAt":  now,
			"workspaceId": input.WorkspaceID,
			"candidateInviteId": input.CandidateInviteID,
		},
		"$setOnInsert": bson.M{
			"createdAt": now,
		},
	}

	coll := dbmongo.GetDatabase().Collection(collection)
	opts := options.FindOneAndUpdate().SetUpsert(true).SetReturnDocument(options.After)
	var doc CandidateExperienceFeedback
	if err := coll.FindOneAndUpdate(ctx, filter, update, opts).Decode(&doc); err != nil {
		return nil, err
	}
	return &doc, nil
}

