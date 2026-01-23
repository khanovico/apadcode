package testconfig

import (
	"context"
	"errors"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	mongodriver "go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"

	dbmongo "github.com/apadlab/portal-backend/pkg/mongo"
)

const collection = "test_config"

var ErrConfigExists = errors.New("test config already exists for workspace")

func EnsureIndexes(ctx context.Context) error {
	coll := dbmongo.GetDatabase().Collection(collection)
	_, err := coll.Indexes().CreateMany(ctx, []mongodriver.IndexModel{
		{
			Keys:    bson.D{{Key: "workspaceId", Value: 1}},
			Options: options.Index().SetUnique(true),
		},
	})
	return err
}

func Create(ctx context.Context, cfg *TestConfig) error {
	now := time.Now().UTC()
	cfg.CreatedAt = now
	cfg.UpdatedAt = now

	coll := dbmongo.GetDatabase().Collection(collection)
	res, err := coll.InsertOne(ctx, cfg)
	if mongodriver.IsDuplicateKeyError(err) {
		return ErrConfigExists
	}
	if err == nil {
		if id, ok := res.InsertedID.(primitive.ObjectID); ok {
			cfg.ID = id
		}
	}
	return err
}

func FindByWorkspaceID(ctx context.Context, workspaceID primitive.ObjectID) (*TestConfig, error) {
	coll := dbmongo.GetDatabase().Collection(collection)
	var cfg TestConfig
	if err := coll.FindOne(ctx, bson.M{"workspaceId": workspaceID}).Decode(&cfg); err != nil {
		if errors.Is(err, mongodriver.ErrNoDocuments) {
			return nil, nil
		}
		return nil, err
	}
	return &cfg, nil
}

func Upsert(ctx context.Context, workspaceID primitive.ObjectID, cfg *TestConfig) (*TestConfig, error) {
	now := time.Now().UTC()
	update := bson.M{
		"$set": bson.M{
			"tracks":          cfg.Tracks,
			"aiVoices":        cfg.AIVoices,
			"scoringAgendas":  cfg.ScoringAgendas,
			"scoringCriteria": cfg.ScoringCriteria,
			"updatedAt":       now,
		},
		"$setOnInsert": bson.M{
			"workspaceId": workspaceID,
			"createdAt":   now,
		},
	}

	opts := options.FindOneAndUpdate().SetUpsert(true).SetReturnDocument(options.After)
	coll := dbmongo.GetDatabase().Collection(collection)
	var out TestConfig
	if err := coll.FindOneAndUpdate(ctx, bson.M{"workspaceId": workspaceID}, update, opts).Decode(&out); err != nil {
		return nil, err
	}
	return &out, nil
}
