package invite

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

const invitesCollection = "invites"

var (
	ErrInviteExists   = errors.New("invite already exists for this email and workspace")
	ErrInviteNotFound = errors.New("invite not found")
)

func EnsureIndexes(ctx context.Context) error {
	coll := dbmongo.GetDatabase().Collection(invitesCollection)
	_, err := coll.Indexes().CreateMany(ctx, []mongodriver.IndexModel{
		{
			Keys:    bson.D{{Key: "token", Value: 1}},
			Options: options.Index().SetUnique(true),
		},
		{
			Keys:    bson.D{{Key: "workspaceId", Value: 1}, {Key: "email", Value: 1}},
			Options: options.Index().SetUnique(true),
		},
		{
			Keys: bson.D{{Key: "workspaceId", Value: 1}, {Key: "expiresAt", Value: 1}},
		},
	})
	return err
}

func Create(ctx context.Context, inv *Invite) error {
	now := time.Now().UTC()
	inv.CreatedAt = now

	coll := dbmongo.GetDatabase().Collection(invitesCollection)
	res, err := coll.InsertOne(ctx, inv)
	if mongodriver.IsDuplicateKeyError(err) {
		return ErrInviteExists
	}
	if err == nil {
		if id, ok := res.InsertedID.(primitive.ObjectID); ok {
			inv.ID = id
		}
	}
	return err
}

func FindByToken(ctx context.Context, token string) (*Invite, error) {
	coll := dbmongo.GetDatabase().Collection(invitesCollection)
	var inv Invite
	if err := coll.FindOne(ctx, bson.M{"token": token}).Decode(&inv); err != nil {
		if errors.Is(err, mongodriver.ErrNoDocuments) {
			return nil, ErrInviteNotFound
		}
		return nil, err
	}
	return &inv, nil
}

func FindByID(ctx context.Context, id primitive.ObjectID, workspaceID primitive.ObjectID) (*Invite, error) {
	coll := dbmongo.GetDatabase().Collection(invitesCollection)
	var inv Invite
	if err := coll.FindOne(ctx, bson.M{"_id": id, "workspaceId": workspaceID}).Decode(&inv); err != nil {
		if errors.Is(err, mongodriver.ErrNoDocuments) {
			return nil, ErrInviteNotFound
		}
		return nil, err
	}
	return &inv, nil
}

func MarkAccepted(ctx context.Context, id interface{}) error {
	coll := dbmongo.GetDatabase().Collection(invitesCollection)
	now := time.Now().UTC()
	_, err := coll.UpdateByID(ctx, id, bson.M{
		"$set": bson.M{"acceptedAt": now},
	})
	return err
}

func UpdateStatus(ctx context.Context, id primitive.ObjectID, workspaceID primitive.ObjectID, status string) error {
	coll := dbmongo.GetDatabase().Collection(invitesCollection)
	res, err := coll.UpdateOne(ctx, bson.M{"_id": id, "workspaceId": workspaceID}, bson.M{
		"$set": bson.M{"status": status},
	})
	if err != nil {
		return err
	}
	if res.MatchedCount == 0 {
		return ErrInviteNotFound
	}
	return nil
}

func Delete(ctx context.Context, id primitive.ObjectID, workspaceID primitive.ObjectID) error {
	coll := dbmongo.GetDatabase().Collection(invitesCollection)
	res, err := coll.DeleteOne(ctx, bson.M{"_id": id, "workspaceId": workspaceID})
	if err != nil {
		return err
	}
	if res.DeletedCount == 0 {
		return ErrInviteNotFound
	}
	return nil
}

func ListByWorkspace(ctx context.Context, workspaceID primitive.ObjectID) ([]Invite, error) {
	coll := dbmongo.GetDatabase().Collection(invitesCollection)
	cur, err := coll.Find(ctx, bson.M{
		"workspaceId": workspaceID,
		"acceptedAt":  bson.M{"$exists": false},
	})
	if err != nil {
		return nil, err
	}
	defer cur.Close(ctx)

	var invites []Invite
	if err := cur.All(ctx, &invites); err != nil {
		return nil, err
	}
	return invites, nil
}
