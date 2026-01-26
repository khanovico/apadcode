package workspace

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

const workspacesCollection = "workspaces"

var ErrWorkspaceExists = errors.New("workspace already exists")

func EnsureIndexes(ctx context.Context) error {
	coll := dbmongo.GetDatabase().Collection(workspacesCollection)
	_, err := coll.Indexes().CreateMany(ctx, []mongodriver.IndexModel{
		{
			Keys:    bson.D{{Key: "slug", Value: 1}},
			Options: options.Index().SetUnique(true),
		},
	})
	return err
}

func Create(ctx context.Context, w *Workspace) error {
	now := time.Now().UTC()
	w.CreatedAt = now
	w.UpdatedAt = now

	coll := dbmongo.GetDatabase().Collection(workspacesCollection)
	res, err := coll.InsertOne(ctx, w)
	if mongodriver.IsDuplicateKeyError(err) {
		return ErrWorkspaceExists
	}
	if err == nil {
		if id, ok := res.InsertedID.(primitive.ObjectID); ok {
			w.ID = id
		}
	}
	return err
}

func FindByID(ctx context.Context, id interface{}) (*Workspace, error) {
	coll := dbmongo.GetDatabase().Collection(workspacesCollection)
	var w Workspace
	if err := coll.FindOne(ctx, bson.M{"_id": id}).Decode(&w); err != nil {
		if errors.Is(err, mongodriver.ErrNoDocuments) {
			return nil, nil
		}
		return nil, err
	}
	return &w, nil
}

func FindByIDs(ctx context.Context, ids []primitive.ObjectID) (map[primitive.ObjectID]*Workspace, error) {
	if len(ids) == 0 {
		return map[primitive.ObjectID]*Workspace{}, nil
	}

	coll := dbmongo.GetDatabase().Collection(workspacesCollection)
	cur, err := coll.Find(ctx, bson.M{"_id": bson.M{"$in": ids}})
	if err != nil {
		return nil, err
	}
	defer cur.Close(ctx)

	workspaces := make(map[primitive.ObjectID]*Workspace)
	for cur.Next(ctx) {
		var w Workspace
		if err := cur.Decode(&w); err != nil {
			return nil, err
		}
		workspaces[w.ID] = &w
	}
	if err := cur.Err(); err != nil {
		return nil, err
	}
	return workspaces, nil
}

func FindBySlug(ctx context.Context, slug string) (*Workspace, error) {
	coll := dbmongo.GetDatabase().Collection(workspacesCollection)
	var w Workspace
	if err := coll.FindOne(ctx, bson.M{"slug": slug}).Decode(&w); err != nil {
		if errors.Is(err, mongodriver.ErrNoDocuments) {
			return nil, nil
		}
		return nil, err
	}
	return &w, nil
}

func ListAllIDs(ctx context.Context) ([]primitive.ObjectID, error) {
	coll := dbmongo.GetDatabase().Collection(workspacesCollection)
	cur, err := coll.Find(ctx, bson.M{}, options.Find().SetProjection(bson.M{"_id": 1}))
	if err != nil {
		return nil, err
	}
	defer cur.Close(ctx)

	ids := make([]primitive.ObjectID, 0)
	for cur.Next(ctx) {
		var row struct {
			ID primitive.ObjectID `bson:"_id"`
		}
		if err := cur.Decode(&row); err != nil {
			return nil, err
		}
		if !row.ID.IsZero() {
			ids = append(ids, row.ID)
		}
	}
	if err := cur.Err(); err != nil {
		return nil, err
	}
	return ids, nil
}

func Update(ctx context.Context, id interface{}, update bson.M) error {
	coll := dbmongo.GetDatabase().Collection(workspacesCollection)
	update["updatedAt"] = time.Now().UTC()
	_, err := coll.UpdateByID(ctx, id, bson.M{"$set": update})
	return err
}

func NormalizeSlug(name string) string {
	slug := strings.ToLower(name)
	slug = strings.TrimSpace(slug)
	slug = strings.ReplaceAll(slug, " ", "-")
	return slug
}
