package cartesia

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/apadlab/portal-backend/pkg/log4v"
)

const (
	defaultBaseURL    = "https://api.cartesia.ai"
	defaultAPIVersion = "2025-04-16"
	defaultModelID    = "sonic-2"
	voicesCacheTTL    = 10 * time.Minute
)

type Voice struct {
	ID   string
	Name string
}

type synthRequest struct {
	ModelID      string       `json:"model_id"`
	Transcript   string       `json:"transcript"`
	Voice        requestVoice `json:"voice"`
	OutputFormat outputFormat `json:"output_format"`
}

type requestVoice struct {
	Mode string `json:"mode"`
	ID   string `json:"id"`
}

type outputFormat struct {
	Container  string `json:"container"`
	Encoding   string `json:"encoding"`
	SampleRate int    `json:"sample_rate"`
}

type listVoicesResponse struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type client struct {
	apiKey     string
	baseURL    string
	apiVersion string
	modelID    string
	httpClient *http.Client

	mu            sync.RWMutex
	cachedVoices  []Voice
	voicesExpires time.Time
}

var defaultClient *client

func Init() error {
	apiKey := strings.TrimSpace(os.Getenv("CARTESIA_API_KEY"))
	if apiKey == "" {
		log4v.Warn("CARTESIA_API_KEY not set, Cartesia features will be disabled")
		return nil
	}

	baseURL := strings.TrimRight(strings.TrimSpace(os.Getenv("CARTESIA_API_BASE_URL")), "/")
	if baseURL == "" {
		baseURL = defaultBaseURL
	}
	apiVersion := strings.TrimSpace(os.Getenv("CARTESIA_API_VERSION"))
	if apiVersion == "" {
		apiVersion = defaultAPIVersion
	}
	modelID := strings.TrimSpace(os.Getenv("CARTESIA_TTS_MODEL_ID"))
	if modelID == "" {
		modelID = defaultModelID
	}

	defaultClient = &client{
		apiKey:     apiKey,
		baseURL:    baseURL,
		apiVersion: apiVersion,
		modelID:    modelID,
		httpClient: &http.Client{Timeout: 30 * time.Second},
	}
	log4v.Info("Cartesia client initialized successfully")
	return nil
}

func IsAvailable() bool {
	return defaultClient != nil
}

func ListVoices(ctx context.Context) ([]Voice, error) {
	if defaultClient == nil {
		return nil, errors.New("cartesia client not initialized")
	}
	return defaultClient.listVoices(ctx)
}

func SynthesizeWav(ctx context.Context, voiceID string, transcript string) ([]byte, error) {
	if defaultClient == nil {
		return nil, errors.New("cartesia client not initialized")
	}
	return defaultClient.synthesizeWav(ctx, voiceID, transcript)
}

func (c *client) listVoices(ctx context.Context) ([]Voice, error) {
	now := time.Now().UTC()

	c.mu.RLock()
	if len(c.cachedVoices) > 0 && now.Before(c.voicesExpires) {
		out := make([]Voice, len(c.cachedVoices))
		copy(out, c.cachedVoices)
		c.mu.RUnlock()
		return out, nil
	}
	c.mu.RUnlock()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.baseURL+"/voices", nil)
	if err != nil {
		return nil, err
	}
	c.applyHeaders(req)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("cartesia list voices failed: status=%d body=%s", resp.StatusCode, strings.TrimSpace(string(body)))
	}

	raw := make([]listVoicesResponse, 0)
	if err := json.Unmarshal(body, &raw); err != nil {
		var wrapped struct {
			Voices []listVoicesResponse `json:"voices"`
			Data   []listVoicesResponse `json:"data"`
		}
		if errWrapped := json.Unmarshal(body, &wrapped); errWrapped != nil {
			return nil, err
		}
		if len(wrapped.Voices) > 0 {
			raw = wrapped.Voices
		} else {
			raw = wrapped.Data
		}
	}

	voices := make([]Voice, 0, len(raw))
	for _, item := range raw {
		id := strings.TrimSpace(item.ID)
		name := strings.TrimSpace(item.Name)
		if id == "" || name == "" {
			continue
		}
		voices = append(voices, Voice{
			ID:   id,
			Name: name,
		})
	}
	if len(voices) == 0 {
		return nil, errors.New("cartesia list voices returned no voices")
	}

	c.mu.Lock()
	c.cachedVoices = voices
	c.voicesExpires = now.Add(voicesCacheTTL)
	c.mu.Unlock()

	out := make([]Voice, len(voices))
	copy(out, voices)
	return out, nil
}

func (c *client) synthesizeWav(ctx context.Context, voiceID string, transcript string) ([]byte, error) {
	voiceID = strings.TrimSpace(voiceID)
	transcript = strings.TrimSpace(transcript)
	if voiceID == "" {
		return nil, errors.New("voice id is required")
	}
	if transcript == "" {
		return nil, errors.New("transcript is required")
	}

	payload := synthRequest{
		ModelID:    c.modelID,
		Transcript: transcript,
		Voice: requestVoice{
			Mode: "id",
			ID:   voiceID,
		},
		OutputFormat: outputFormat{
			Container:  "wav",
			Encoding:   "pcm_s16le",
			SampleRate: 24000,
		},
	}
	data, err := json.Marshal(payload)
	if err != nil {
		return nil, err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+"/tts/bytes", bytes.NewReader(data))
	if err != nil {
		return nil, err
	}
	c.applyHeaders(req)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "audio/wav")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("cartesia synth failed: status=%d body=%s", resp.StatusCode, strings.TrimSpace(string(body)))
	}
	return body, nil
}

func (c *client) applyHeaders(req *http.Request) {
	req.Header.Set("X-API-Key", c.apiKey)
	req.Header.Set("Cartesia-Version", c.apiVersion)
	req.Header.Set("Accept", "application/json")
}
