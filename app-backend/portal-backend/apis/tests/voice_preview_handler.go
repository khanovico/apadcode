package tests

import (
	"net/http"
	"strings"

	"go.mongodb.org/mongo-driver/bson/primitive"

	"github.com/apadlab/portal-backend/models/testconfig"
	"github.com/apadlab/portal-backend/pkg/cartesia"
	"github.com/apadlab/portal-backend/pkg/contextx"
	httputil "github.com/apadlab/portal-backend/pkg/http"
	"github.com/apadlab/portal-backend/pkg/log4v"
)

const defaultVoicePreviewScript = "Hello, I'm your AI interviewer. Please walk me through your approach step by step as you solve this problem."

// GetAIVoicePreview godoc
// @Summary Get AI voice preview audio for a workspace
// @Tags Tests
// @Produce audio/wav
// @Security BearerAuth
// @Param workspaceId path string true "Workspace ID"
// @Param voiceId query string true "AI voice option ID"
// @Success 200 {string} string "binary audio stream"
// @Failure 400 {object} httputil.ErrorResponse
// @Failure 401 {object} httputil.ErrorResponse
// @Failure 404 {object} httputil.ErrorResponse
// @Failure 503 {object} httputil.ErrorResponse
// @Failure 500 {object} httputil.ErrorResponse
// @Router /api/v1/workspaces/{workspaceId}/test-config/voice-preview [get]
func getAIVoicePreviewHandler(w http.ResponseWriter, r *http.Request) {
	authCtx, ok := contextx.GetAuth(r.Context())
	if !ok || authCtx.WorkspaceID.IsZero() {
		httputil.RespondError(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	rawVoiceID := strings.TrimSpace(r.URL.Query().Get("voiceId"))
	if rawVoiceID == "" {
		httputil.RespondError(w, http.StatusBadRequest, "voiceId is required")
		return
	}
	voiceOptionID, err := primitive.ObjectIDFromHex(rawVoiceID)
	if err != nil {
		httputil.RespondError(w, http.StatusBadRequest, "invalid voiceId")
		return
	}

	if !cartesia.IsAvailable() {
		httputil.RespondError(w, http.StatusServiceUnavailable, "voice preview is unavailable")
		return
	}

	cfg, err := testconfig.FindByWorkspaceID(r.Context(), authCtx.WorkspaceID)
	if err != nil {
		log4v.WithError(err).WithField("workspaceId", authCtx.WorkspaceID.Hex()).Error("failed to load test config for voice preview")
		httputil.RespondError(w, http.StatusInternalServerError, "failed to load test config")
		return
	}

	providerVoiceID, _, err := resolveProviderVoiceID(r.Context(), cfg, voiceOptionID)
	if err != nil {
		httputil.RespondError(w, http.StatusNotFound, "voice option not found")
		return
	}

	audio, err := cartesia.SynthesizeWav(r.Context(), providerVoiceID, defaultVoicePreviewScript)
	if err != nil {
		log4v.WithError(err).WithField("workspaceId", authCtx.WorkspaceID.Hex()).WithField("voiceId", providerVoiceID).Error("failed to synthesize voice preview")
		httputil.RespondError(w, http.StatusInternalServerError, "failed to generate voice preview")
		return
	}

	w.Header().Set("Content-Type", "audio/wav")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(audio)
}
