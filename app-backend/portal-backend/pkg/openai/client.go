package openai

import (
	"os"

	"github.com/apadlab/portal-backend/pkg/log4v"
	oaiclient "github.com/sashabaranov/go-openai"
)

var client *oaiclient.Client

func Init() error {
	apiKey := os.Getenv("OPENAI_API_KEY")
	if apiKey == "" {
		log4v.Warn("OPENAI_API_KEY not set, OpenAI features will be disabled")
		return nil
	}

	client = oaiclient.NewClient(apiKey)
	log4v.Info("OpenAI client initialized successfully")
	return nil
}

func GetClient() *oaiclient.Client {
	return client
}

func IsAvailable() bool {
	return client != nil
}
