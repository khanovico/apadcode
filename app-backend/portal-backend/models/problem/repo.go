package problem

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

const collection = "problems"

func EnsureIndexes(ctx context.Context) error {
	coll := dbmongo.GetDatabase().Collection(collection)
	_, err := coll.Indexes().CreateMany(ctx, []mongodriver.IndexModel{
		{
			Keys: bson.D{{Key: "workspaceId", Value: 1}, {Key: "title", Value: 1}},
		},
		{
			Keys: bson.D{{Key: "workspaceId", Value: 1}, {Key: "updatedAt", Value: -1}},
		},
		{
			Keys: bson.D{{Key: "workspaceId", Value: 1}, {Key: "tags", Value: 1}},
		},
		{
			Keys: bson.D{{Key: "workspaceId", Value: 1}, {Key: "status", Value: 1}},
		},
	})
	return err
}

func Create(ctx context.Context, p *Problem) error {
	now := time.Now().UTC()
	if p.Status == "" {
		p.Status = StatusDraft
	}
	if p.Version == 0 {
		p.Version = 1
	}
	p.CreatedAt = now
	p.UpdatedAt = now
	coll := dbmongo.GetDatabase().Collection(collection)
	res, err := coll.InsertOne(ctx, p)
	if err == nil {
		if id, ok := res.InsertedID.(primitive.ObjectID); ok {
			p.ID = id
		}
	}
	return err
}

func Update(ctx context.Context, id primitive.ObjectID, workspaceID primitive.ObjectID, update bson.M) error {
	update["updatedAt"] = time.Now().UTC()
	if samples, ok := update["samples"]; ok {
		if list, ok2 := samples.([]map[string]string); ok2 {
			converted := make([]Sample, 0, len(list))
			for _, s := range list {
				converted = append(converted, Sample{Input: s["input"], Output: s["output"]})
			}
			update["samples"] = converted
		}
	}
	coll := dbmongo.GetDatabase().Collection(collection)
	_, err := coll.UpdateOne(ctx, bson.M{"_id": id, "workspaceId": workspaceID}, bson.M{"$set": update})
	return err
}

type ListParams struct {
	WorkspaceID primitive.ObjectID
	Search      string
	Tags        []string
	Difficulty  []string
	Statuses    []string
	Skip        int64
	Limit       int64
	Sort        bson.D
}

func List(ctx context.Context, params ListParams) ([]Problem, int64, error) {
	match := bson.M{"workspaceId": params.WorkspaceID}
	if params.Search != "" {
		rx := primitive.Regex{Pattern: ".*" + strings.ReplaceAll(params.Search, ".", "\\.") + ".*", Options: "i"}
		match["title"] = rx
	}
	if len(params.Tags) > 0 {
		match["tags"] = bson.M{"$in": params.Tags}
	}
	if len(params.Difficulty) > 0 {
		match["difficulty"] = bson.M{"$in": params.Difficulty}
	}
	if len(params.Statuses) > 0 {
		match["status"] = bson.M{"$in": params.Statuses}
	}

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

	var problems []Problem
	if err := cur.All(ctx, &problems); err != nil {
		return nil, 0, err
	}

	return problems, total, nil
}

func FindByID(ctx context.Context, id primitive.ObjectID, workspaceID primitive.ObjectID) (*Problem, error) {
	coll := dbmongo.GetDatabase().Collection(collection)
	var p Problem
	if err := coll.FindOne(ctx, bson.M{"_id": id, "workspaceId": workspaceID}).Decode(&p); err != nil {
		if err == mongodriver.ErrNoDocuments {
			return nil, nil
		}
		return nil, err
	}
	return &p, nil
}
