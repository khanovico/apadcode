package ably

import (
	"os"

	"github.com/ably/ably-go/ably"

	"github.com/apadlab/portal-backend/pkg/log4v"
)

var client *ably.Realtime

func Init() error {
	apiKey := os.Getenv("ABLY_FULL_ACCESS_KEY")
	if apiKey == "" {
		log4v.Fatal("ABLY_FULL_ACCESS_KEY environment variable is not set")
	}

	var err error
	client, err = ably.NewRealtime(
		ably.WithKey(apiKey),
	)
	if err != nil {
		log4v.WithError(err).Error("Failed to initialize Ably client")
		return err
	}

	log4v.Info("Ably client initialized successfully")
	return nil
}

func GetClient() *ably.Realtime {
	return client
}

func Close() {
	if client != nil {
		client.Close()
	}
}

