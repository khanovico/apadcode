package tests

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	"go.mongodb.org/mongo-driver/bson/primitive"

	"github.com/apadlab/portal-backend/models/testconfig"
	"github.com/apadlab/portal-backend/pkg/contextx"
	httputil "github.com/apadlab/portal-backend/pkg/http"
	"github.com/apadlab/portal-backend/pkg/log4v"
)

// GetTestConfig godoc
// @Summary Get test configuration for a workspace
// @Tags Tests
// @Produce json
// @Security BearerAuth
// @Param workspaceId path string true "Workspace ID"
// @Success 200 {object} testConfigResponse
// @Failure 401 {object} httputil.ErrorResponse
// @Failure 500 {object} httputil.ErrorResponse
// @Router /api/v1/workspaces/{workspaceId}/test-config [get]
func getTestConfigHandler(w http.ResponseWriter, r *http.Request) {
	authCtx, ok := contextx.GetAuth(r.Context())
	if !ok || authCtx.WorkspaceID.IsZero() {
		httputil.RespondError(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	cfg, err := testconfig.FindByWorkspaceID(r.Context(), authCtx.WorkspaceID)
	if err != nil {
		log4v.WithError(err).Error("failed to load test config")
		httputil.RespondError(w, http.StatusInternalServerError, "failed to load test config")
		return
	}

	if cfg == nil {
		cfg = testconfig.DefaultConfig(authCtx.WorkspaceID)
		if err := testconfig.Create(r.Context(), cfg); err != nil {
			if errors.Is(err, testconfig.ErrConfigExists) {
				cfg, err = testconfig.FindByWorkspaceID(r.Context(), authCtx.WorkspaceID)
			}
			if err != nil || cfg == nil {
				log4v.WithError(err).Error("failed to create default test config")
				httputil.RespondError(w, http.StatusInternalServerError, "failed to create default test config")
				return
			}
		}
	}

	respondTestConfig(r.Context(), w, cfg)
}

// UpdateTestConfig godoc
// @Summary Update test configuration for a workspace
// @Tags Tests
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param workspaceId path string true "Workspace ID"
// @Param payload body testConfigRequest true "Test config payload"
// @Success 200 {object} testConfigResponse
// @Failure 400 {object} httputil.ErrorResponse
// @Failure 401 {object} httputil.ErrorResponse
// @Failure 403 {object} httputil.ErrorResponse
// @Failure 500 {object} httputil.ErrorResponse
// @Router /api/v1/workspaces/{workspaceId}/test-config [put]
func updateTestConfigHandler(w http.ResponseWriter, r *http.Request) {
	authCtx, ok := contextx.GetAuth(r.Context())
	if !ok || authCtx.WorkspaceID.IsZero() {
		httputil.RespondError(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	var req testConfigRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httputil.RespondError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	cfg, err := buildTestConfig(req, authCtx.WorkspaceID)
	if err != nil {
		httputil.RespondError(w, http.StatusBadRequest, err.Error())
		return
	}

	saved, err := testconfig.Upsert(r.Context(), authCtx.WorkspaceID, cfg)
	if err != nil {
		log4v.WithError(err).Error("failed to update test config")
		httputil.RespondError(w, http.StatusInternalServerError, "failed to update test config")
		return
	}

	respondTestConfig(r.Context(), w, saved)
}

func buildTestConfig(req testConfigRequest, workspaceID primitive.ObjectID) (*testconfig.TestConfig, error) {
	tracks, err := normalizeTracks(req.Tracks)
	if err != nil {
		return nil, err
	}
	voices, err := normalizeAIVoices(req.AIVoices)
	if err != nil {
		return nil, err
	}
	agendas, err := normalizeScoringAgendas(req.ScoringAgendas)
	if err != nil {
		return nil, err
	}
	criteria, err := normalizeScoringCriteria(req.ScoringCriteria)
	if err != nil {
		return nil, err
	}

	return &testconfig.TestConfig{
		WorkspaceID:     workspaceID,
		Tracks:          tracks,
		AIVoices:        voices,
		ScoringAgendas:  agendas,
		ScoringCriteria: criteria,
	}, nil
}

func normalizeTracks(items []trackOptionRequest) ([]testconfig.TrackOption, error) {
	out := make([]testconfig.TrackOption, 0, len(items))
	for _, item := range items {
		name := strings.TrimSpace(item.Name)
		if name == "" {
			return nil, errors.New("track name is required")
		}
		id := item.ID
		if id.IsZero() {
			id = primitive.NewObjectID()
		}
		out = append(out, testconfig.TrackOption{ID: id, Name: name})
	}
	return out, nil
}

func normalizeAIVoices(items []aiVoiceRequest) ([]testconfig.AIVoiceOption, error) {
	out := make([]testconfig.AIVoiceOption, 0, len(items))
	for _, item := range items {
		name := strings.TrimSpace(item.Name)
		if name == "" {
			return nil, errors.New("ai voice name is required")
		}
		id := item.ID
		if id.IsZero() {
			id = primitive.NewObjectID()
		}
		out = append(out, testconfig.AIVoiceOption{
			ID:   id,
			Name: name,
			URL:  strings.TrimSpace(item.URL),
		})
	}
	return out, nil
}

func normalizeScoringAgendas(items []scoringAgendaRequest) ([]testconfig.ScoringAgendaOption, error) {
	out := make([]testconfig.ScoringAgendaOption, 0, len(items))
	for _, item := range items {
		agenda := strings.TrimSpace(item.Agenda)
		if agenda == "" {
			return nil, errors.New("scoring agenda is required")
		}
		id := item.ID
		if id.IsZero() {
			id = primitive.NewObjectID()
		}
		out = append(out, testconfig.ScoringAgendaOption{
			ID:          id,
			Agenda:      agenda,
			Description: strings.TrimSpace(item.Description),
		})
	}
	return out, nil
}

func normalizeScoringCriteria(items []scoringCriteriaRequest) ([]testconfig.ScoringCriteriaOption, error) {
	out := make([]testconfig.ScoringCriteriaOption, 0, len(items))
	for _, item := range items {
		name := strings.TrimSpace(item.Name)
		if name == "" {
			return nil, errors.New("scoring criteria name is required")
		}
		id := item.ID
		if id.IsZero() {
			id = primitive.NewObjectID()
		}
		out = append(out, testconfig.ScoringCriteriaOption{
			ID:          id,
			Name:        name,
			Description: strings.TrimSpace(item.Description),
		})
	}
	return out, nil
}

func respondTestConfig(ctx context.Context, w http.ResponseWriter, cfg *testconfig.TestConfig) {
	resp := testConfigResponse{
		ID:                 cfg.ID,
		WorkspaceID:        cfg.WorkspaceID,
		MaxProblemsPerTest: maxProblemsPerTestLimit(),
		MaxCriteriaPerTest: maxCriteriaPerTestLimit(),
		Tracks:             make([]trackOptionResponse, 0, len(cfg.Tracks)),
		AIVoices:           buildAIVoiceResponses(ctx, cfg),
		ScoringAgendas:     make([]scoringAgendaResponse, 0, len(cfg.ScoringAgendas)),
		ScoringCriteria:    make([]scoringCriteriaResponse, 0, len(cfg.ScoringCriteria)),
		UpdatedAtUnix:      cfg.UpdatedAt.Unix(),
		CreatedAtUnix:      cfg.CreatedAt.Unix(),
	}

	for _, item := range cfg.Tracks {
		resp.Tracks = append(resp.Tracks, trackOptionResponse{
			ID:   item.ID,
			Name: item.Name,
		})
	}
	for _, item := range cfg.ScoringAgendas {
		resp.ScoringAgendas = append(resp.ScoringAgendas, scoringAgendaResponse{
			ID:          item.ID,
			Agenda:      item.Agenda,
			Description: item.Description,
		})
	}
	for _, item := range cfg.ScoringCriteria {
		resp.ScoringCriteria = append(resp.ScoringCriteria, scoringCriteriaResponse{
			ID:          item.ID,
			Name:        item.Name,
			Description: item.Description,
		})
	}

	httputil.RespondJSON(w, http.StatusOK, resp)
}
