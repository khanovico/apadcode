package tests

import (
	"context"
	"crypto/sha1"
	"errors"
	"sort"
	"strings"

	"go.mongodb.org/mongo-driver/bson/primitive"

	"github.com/apadlab/portal-backend/models/testconfig"
	"github.com/apadlab/portal-backend/pkg/cartesia"
	"github.com/apadlab/portal-backend/pkg/log4v"
)

var legacyDummyVoiceNames = map[string]struct{}{
	"calm":     {},
	"clarity":  {},
	"focused":  {},
	"balanced": {},
	"precise":  {},
}

func buildAIVoiceResponses(ctx context.Context, cfg *testconfig.TestConfig) []aiVoiceResponse {
	voices := loadCartesiaVoiceOptions(ctx)
	if cartesia.IsAvailable() {
		return voices
	}

	out := make([]aiVoiceResponse, 0, len(cfg.AIVoices))
	for _, item := range cfg.AIVoices {
		if _, isLegacyDummy := legacyDummyVoiceNames[strings.ToLower(strings.TrimSpace(item.Name))]; isLegacyDummy {
			continue
		}
		out = append(out, aiVoiceResponse{
			ID:   item.ID,
			Name: item.Name,
			URL:  item.URL,
		})
	}
	return out
}

func resolveProviderVoiceID(
	ctx context.Context,
	cfg *testconfig.TestConfig,
	optionID primitive.ObjectID,
) (string, string, error) {
	if optionID.IsZero() {
		return "", "", errors.New("voice option id is required")
	}

	if cartesia.IsAvailable() {
		voices, err := cartesia.ListVoices(ctx)
		if err != nil {
			log4v.WithError(err).Warn("failed to load cartesia voices for preview")
		} else {
			for _, voice := range voices {
				if voiceOptionIDFromProviderID(voice.ID) == optionID {
					return voice.ID, voice.Name, nil
				}
			}
		}
	}

	if cfg != nil {
		for _, option := range cfg.AIVoices {
			if option.ID == optionID && strings.TrimSpace(option.URL) != "" {
				return strings.TrimSpace(option.URL), strings.TrimSpace(option.Name), nil
			}
		}
	}

	return "", "", errors.New("voice option not found")
}

func loadCartesiaVoiceOptions(ctx context.Context) []aiVoiceResponse {
	if !cartesia.IsAvailable() {
		return nil
	}

	voices, err := cartesia.ListVoices(ctx)
	if err != nil {
		log4v.WithError(err).Warn("failed to load cartesia voices")
		return nil
	}
	sort.SliceStable(voices, func(i, j int) bool {
		return strings.ToLower(voices[i].Name) < strings.ToLower(voices[j].Name)
	})

	out := make([]aiVoiceResponse, 0, len(voices))
	for _, voice := range voices {
		providerID := strings.TrimSpace(voice.ID)
		name := strings.TrimSpace(voice.Name)
		if providerID == "" || name == "" {
			continue
		}
		out = append(out, aiVoiceResponse{
			ID:   voiceOptionIDFromProviderID(providerID),
			Name: name,
			URL:  providerID,
		})
	}
	return out
}

func voiceOptionIDFromProviderID(providerID string) primitive.ObjectID {
	sum := sha1.Sum([]byte("cartesia:" + strings.TrimSpace(providerID)))
	var oid primitive.ObjectID
	copy(oid[:], sum[:12])
	return oid
}
