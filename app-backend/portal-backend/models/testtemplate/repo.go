package testtemplate

import (
	"context"
	"strings"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	mongodriver "go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"

	dbmongo "github.com/apadlab/portal-backend/pkg/mongo"
)

const collection = "tests"

func EnsureIndexes(ctx context.Context) error {
	coll := dbmongo.GetDatabase().Collection(collection)
	_, err := coll.Indexes().CreateMany(ctx, []mongodriver.IndexModel{
		{
			Keys: bson.D{{Key: "workspaceId", Value: 1}, {Key: "updatedAt", Value: -1}},
		},
		{
			Keys: bson.D{{Key: "workspaceId", Value: 1}, {Key: "trackId", Value: 1}},
		},
		{
			Keys: bson.D{{Key: "workspaceId", Value: 1}, {Key: "status", Value: 1}},
		},
		{
			Keys: bson.D{{Key: "workspaceId", Value: 1}, {Key: "name", Value: 1}},
		},
	})
	return err
}

func Create(ctx context.Context, t *TestTemplate) error {
	now := time.Now().UTC()
	if t.Status == "" {
		t.Status = StatusDraft
	}
	t.CreatedAt = now
	t.UpdatedAt = now
	coll := dbmongo.GetDatabase().Collection(collection)
	res, err := coll.InsertOne(ctx, t)
	if err == nil {
		if id, ok := res.InsertedID.(primitive.ObjectID); ok {
			t.ID = id
		}
	}
	return err
}

func Update(ctx context.Context, id primitive.ObjectID, workspaceID primitive.ObjectID, update bson.M) error {
	update["updatedAt"] = time.Now().UTC()
	coll := dbmongo.GetDatabase().Collection(collection)
	_, err := coll.UpdateOne(ctx, bson.M{"_id": id, "workspaceId": workspaceID}, bson.M{"$set": update})
	return err
}

func FindByID(ctx context.Context, id primitive.ObjectID, workspaceID primitive.ObjectID) (*TestTemplate, error) {
	coll := dbmongo.GetDatabase().Collection(collection)
	var t TestTemplate
	if err := coll.FindOne(ctx, bson.M{"_id": id, "workspaceId": workspaceID}).Decode(&t); err != nil {
		if err == mongodriver.ErrNoDocuments {
			return nil, nil
		}
		return nil, err
	}
	return &t, nil
}

func Delete(ctx context.Context, id primitive.ObjectID, workspaceID primitive.ObjectID) (bool, error) {
	coll := dbmongo.GetDatabase().Collection(collection)
	res, err := coll.DeleteOne(ctx, bson.M{"_id": id, "workspaceId": workspaceID})
	if err != nil {
		return false, err
	}
	return res.DeletedCount > 0, nil
}

type ListParams struct {
	WorkspaceID primitive.ObjectID
	Search      string
	TrackIDs    []primitive.ObjectID
	Statuses    []string
	Skip        int64
	Limit       int64
	Sort        bson.D
}

func buildMatch(params ListParams) bson.M {
	match := bson.M{"workspaceId": params.WorkspaceID}
	if params.Search != "" {
		rx := primitive.Regex{Pattern: ".*" + strings.ReplaceAll(params.Search, ".", "\\.") + ".*", Options: "i"}
		match["name"] = rx
	}
	if len(params.TrackIDs) > 0 {
		match["trackId"] = bson.M{"$in": params.TrackIDs}
	}
	if len(params.Statuses) > 0 {
		match["status"] = bson.M{"$in": params.Statuses}
	}
	return match
}

func List(ctx context.Context, params ListParams) ([]TestTemplate, int64, error) {
	match := buildMatch(params)

	coll := dbmongo.GetDatabase().Collection(collection)
	total, err := coll.CountDocuments(ctx, match)
	if err != nil {
		return nil, 0, err
	}

	findOpts := options.Find().SetSkip(params.Skip).SetLimit(params.Limit)
	if len(params.Sort) > 0 {
		findOpts.SetSort(params.Sort)
	} else {
		findOpts.SetSort(bson.D{{Key: "updatedAt", Value: -1}})
	}

	cur, err := coll.Find(ctx, match, findOpts)
	if err != nil {
		return nil, 0, err
	}
	defer cur.Close(ctx)

	var tests []TestTemplate
	if err := cur.All(ctx, &tests); err != nil {
		return nil, 0, err
	}

	return tests, total, nil
}
