package mongo

import (
	"context"
	"os"
	"time"

	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"

	"github.com/apadlab/portal-backend/pkg/log4v"
)

var client *mongo.Client
var database *mongo.Database

func Init() error {
	connStr := os.Getenv("MONGO_CONN_STR")
	if connStr == "" {
		log4v.Fatal("MONGO_CONN_STR environment variable is not set")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	var err error
	client, err = mongo.Connect(ctx, options.Client().ApplyURI(connStr))
	if err != nil {
		log4v.WithError(err).Error("Failed to connect to MongoDB")
		return err
	}

	if err := client.Ping(ctx, nil); err != nil {
		log4v.WithError(err).Error("Failed to ping MongoDB")
		return err
	}

	dbName := os.Getenv("MONGO_DB_NAME")
	if dbName == "" {
		dbName = "portal"
	}

	database = client.Database(dbName)
	log4v.Info("MongoDB connected successfully")

	return nil
}

func GetClient() *mongo.Client {
	return client
}

func GetDatabase() *mongo.Database {
	return database
}

func Close() error {
	if client != nil {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		return client.Disconnect(ctx)
	}
	return nil
}
