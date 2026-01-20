package user

import (
	"context"
	"errors"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	mongodriver "go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"

	"github.com/apadlab/portal-backend/pkg/log4v"
	dbmongo "github.com/apadlab/portal-backend/pkg/mongo"
)

const usersCollection = "users"

var ErrUserExists = errors.New("user already exists")

func EnsureIndexes(ctx context.Context) error {
	coll := dbmongo.GetDatabase().Collection(usersCollection)
	_, err := coll.Indexes().CreateOne(ctx, mongodriver.IndexModel{
		Keys:    bson.D{{Key: "email", Value: 1}},
		Options: options.Index().SetUnique(true),
	})
	return err
}

func Create(ctx context.Context, u *User) error {
	now := time.Now().UTC()
	u.CreatedAt = now
	u.UpdatedAt = now

	coll := dbmongo.GetDatabase().Collection(usersCollection)
	res, err := coll.InsertOne(ctx, u)
	if mongodriver.IsDuplicateKeyError(err) {
		return ErrUserExists
	}
	if err == nil {
		if id, ok := res.InsertedID.(primitive.ObjectID); ok {
			u.ID = id
		}
	}
	return err
}

func FindByEmail(ctx context.Context, email string) (*User, error) {
	coll := dbmongo.GetDatabase().Collection(usersCollection)
	var u User
	if err := coll.FindOne(ctx, bson.M{"email": email}).Decode(&u); err != nil {
		if errors.Is(err, mongodriver.ErrNoDocuments) {
			return nil, nil
		}
		log4v.WithError(err).Error("FindByEmail failed")
		return nil, err
	}
	return &u, nil
}

func FindByID(ctx context.Context, id interface{}) (*User, error) {
	coll := dbmongo.GetDatabase().Collection(usersCollection)
	var u User
	if err := coll.FindOne(ctx, bson.M{"_id": id}).Decode(&u); err != nil {
		if errors.Is(err, mongodriver.ErrNoDocuments) {
			return nil, nil
		}
		return nil, err
	}
	return &u, nil
}
