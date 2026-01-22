package membership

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

const membershipCollection = "memberships"

var ErrMembershipExists = errors.New("membership already exists")

func EnsureIndexes(ctx context.Context) error {
	coll := dbmongo.GetDatabase().Collection(membershipCollection)
	_, err := coll.Indexes().CreateMany(ctx, []mongodriver.IndexModel{
		{
			Keys:    bson.D{{Key: "workspaceId", Value: 1}, {Key: "userId", Value: 1}},
			Options: options.Index().SetUnique(true),
		},
		{
			Keys: bson.D{{Key: "workspaceId", Value: 1}, {Key: "role", Value: 1}},
		},
	})
	return err
}

func Create(ctx context.Context, m *Membership) error {
	now := time.Now().UTC()
	m.CreatedAt = now

	coll := dbmongo.GetDatabase().Collection(membershipCollection)
	res, err := coll.InsertOne(ctx, m)
	if mongodriver.IsDuplicateKeyError(err) {
		return ErrMembershipExists
	}
	if err == nil {
		if id, ok := res.InsertedID.(primitive.ObjectID); ok {
			m.ID = id
		}
	}
	return err
}

func FindByUserAndWorkspace(ctx context.Context, userID, workspaceID interface{}) (*Membership, error) {
	coll := dbmongo.GetDatabase().Collection(membershipCollection)
	var m Membership
	if err := coll.FindOne(ctx, bson.M{
		"userId":      userID,
		"workspaceId": workspaceID,
	}).Decode(&m); err != nil {
		if errors.Is(err, mongodriver.ErrNoDocuments) {
			return nil, nil
		}
		return nil, err
	}
	return &m, nil
}

func ListUserWorkspaces(ctx context.Context, userID interface{}) ([]Membership, error) {
	coll := dbmongo.GetDatabase().Collection(membershipCollection)
	cur, err := coll.Find(ctx, bson.M{"userId": userID})
	if err != nil {
		return nil, err
	}
	defer cur.Close(ctx)

	var memberships []Membership
	if err := cur.All(ctx, &memberships); err != nil {
		return nil, err
	}
	return memberships, nil
}

func CountByWorkspace(ctx context.Context, workspaceID primitive.ObjectID) (int64, error) {
	coll := dbmongo.GetDatabase().Collection(membershipCollection)
	return coll.CountDocuments(ctx, bson.M{"workspaceId": workspaceID})
}

func ListByWorkspace(ctx context.Context, workspaceID primitive.ObjectID, skip, limit int64) ([]Membership, error) {
	opts := options.Find().SetSkip(skip).SetLimit(limit).SetSort(bson.M{"createdAt": -1})
	coll := dbmongo.GetDatabase().Collection(membershipCollection)
	cur, err := coll.Find(ctx, bson.M{"workspaceId": workspaceID}, opts)
	if err != nil {
		return nil, err
	}
	defer cur.Close(ctx)

	var memberships []Membership
	if err := cur.All(ctx, &memberships); err != nil {
		return nil, err
	}
	return memberships, nil
}
