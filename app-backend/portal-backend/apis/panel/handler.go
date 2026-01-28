package panel

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os/exec"
	"regexp"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/gorilla/mux"
	"github.com/livekit/protocol/livekit"
	"go.mongodb.org/mongo-driver/bson/primitive"

	"github.com/apadlab/portal-backend/models/candidateinvite"
	"github.com/apadlab/portal-backend/models/problem"
	"github.com/apadlab/portal-backend/models/testconfig"
	"github.com/apadlab/portal-backend/models/testtemplate"
	"github.com/apadlab/portal-backend/pkg/contextx"
	"github.com/apadlab/portal-backend/pkg/evaluation"
	httputil "github.com/apadlab/portal-backend/pkg/http"
	lksdkpkg "github.com/apadlab/portal-backend/pkg/livekit"
	"github.com/apadlab/portal-backend/pkg/log4v"
	"github.com/apadlab/portal-backend/utils"
)

// Join godoc
// @Summary Join a LiveKit room for a candidate session
// @Tags Panel
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param payload body JoinRequest true "Join request"
// @Success 200 {object} JoinResponse
// @Failure 400 {object} httputil.ErrorResponse
// @Failure 401 {object} httputil.ErrorResponse
// @Failure 404 {object} httputil.ErrorResponse
// @Failure 500 {object} httputil.ErrorResponse
// @Router /api/v1/panel/join [post]
func Join(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	inviteCtx, ok := contextx.GetCandidateInvite(ctx)
	if !ok {
		httputil.RespondError(w, http.StatusUnauthorized, "missing invite context")
		return
	}

	inviteID, err := primitive.ObjectIDFromHex(inviteCtx.InviteID)
	if err != nil {
		httputil.RespondError(w, http.StatusUnauthorized, "invalid invite id")
		return
	}

	var joinReq JoinRequest
	if err := json.NewDecoder(r.Body).Decode(&joinReq); err != nil {
		log4v.WithError(err).Error("Failed to decode join request")
		httputil.RespondError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	if joinReq.ProblemID == "" {
		log4v.Error("Missing problem_id in join request")
		httputil.RespondError(w, http.StatusBadRequest, "Missing problem_id")
		return
	}

	workspaceID, err := primitive.ObjectIDFromHex(inviteCtx.WorkspaceID)
	if err != nil {
		httputil.RespondError(w, http.StatusUnauthorized, "invalid workspace id")
		return
	}

	testID, err := primitive.ObjectIDFromHex(inviteCtx.TestID)
	if err != nil {
		httputil.RespondError(w, http.StatusUnauthorized, "invalid test id")
		return
	}

	problemID, err := primitive.ObjectIDFromHex(joinReq.ProblemID)
	if err != nil {
		log4v.WithError(err).WithField("problem_id", joinReq.ProblemID).Error("Invalid problem ID format")
		httputil.RespondError(w, http.StatusBadRequest, "Invalid problem_id format")
		return
	}

	test, err := testtemplate.FindByID(ctx, testID, workspaceID)
	if err != nil {
		log4v.WithError(err).WithField("test_id", inviteCtx.TestID).Error("Failed to fetch test for invite")
		httputil.RespondError(w, http.StatusInternalServerError, "Failed to fetch test")
		return
	}
	if test == nil {
		httputil.RespondError(w, http.StatusNotFound, "test not found")
		return
	}

	_ = candidateinvite.UpdateStatus(ctx, inviteID, workspaceID, candidateinvite.StatusInProgress)

	allowed := false
	for _, id := range test.ProblemIDs {
		if id == problemID {
			allowed = true
			break
		}
	}
	if !allowed {
		httputil.RespondError(w, http.StatusNotFound, "problem not found")
		return
	}

	p, err := problem.FindByID(ctx, problemID, workspaceID)
	if err != nil {
		log4v.WithError(err).WithField("problem_id", joinReq.ProblemID).Error("Problem not found")
		httputil.RespondError(w, http.StatusNotFound, "Problem not found")
		return
	}
	if p == nil {
		httputil.RespondError(w, http.StatusNotFound, "Problem not found")
		return
	}

	apiProblem := convertToJoinProblem(p)
	metadata := struct {
		JoinProblem
		WorkspaceID string `json:"workspace_id"`
		InviteID    string `json:"invite_id"`
		TestID      string `json:"test_id"`
	}{
		JoinProblem: apiProblem,
		WorkspaceID: workspaceID.Hex(),
		InviteID:    inviteID.Hex(),
		TestID:      testID.Hex(),
	}
	problemJSON, err := json.Marshal(metadata)
	if err != nil {
		log4v.WithError(err).WithField("problem_id", joinReq.ProblemID).Error("Failed to marshal problem to JSON")
		httputil.RespondError(w, http.StatusInternalServerError, "Failed to serialize problem")
		return
	}

	roomService := lksdkpkg.GetRoomService()
	if roomService == nil {
		log4v.Error("LiveKit room service not initialized")
		httputil.RespondError(w, http.StatusInternalServerError, "LiveKit service not available")
		return
	}

	roomName := "room-" + uuid.New().String()
	participantIdentity := "participant-" + uuid.New().String()

	log4v.WithField("room", roomName).WithField("problem_id", joinReq.ProblemID).Debug("Creating LiveKit room with problem in metadata")

	_, err = roomService.CreateRoom(ctx, &livekit.CreateRoomRequest{
		Name:            roomName,
		EmptyTimeout:    300,
		MaxParticipants: 10,
		Metadata:        string(problemJSON),
	})
	if err != nil {
		log4v.WithError(err).WithField("room", roomName).Error("Failed to create LiveKit room")
		httputil.RespondError(w, http.StatusInternalServerError, "Failed to create room")
		return
	}

	log4v.WithField("room", roomName).WithField("problem_id", joinReq.ProblemID).Info("LiveKit room created successfully")

	if err := candidateinvite.UpdateRoomName(ctx, inviteID, workspaceID, roomName); err != nil {
		log4v.WithError(err).WithField("invite", inviteCtx.InviteID).WithField("room", roomName).Warn("Failed to store invite room name")
	}

	at, err := lksdkpkg.CreateAccessToken(participantIdentity, roomName)
	if err != nil {
		log4v.WithError(err).WithField("room", roomName).Error("Failed to create access token")
		httputil.RespondError(w, http.StatusInternalServerError, "Failed to create access token")
		return
	}

	token, err := at.ToJWT()
	if err != nil {
		log4v.WithError(err).WithField("room", roomName).Error("Failed to generate JWT token")
		httputil.RespondError(w, http.StatusInternalServerError, "Failed to generate token")
		return
	}

	log4v.WithField("room", roomName).WithField("participant", participantIdentity).Debug("Access token generated")

	httputil.RespondJSON(w, http.StatusOK, JoinResponse{
		RoomName: roomName,
		Token:    token,
		URL:      lksdkpkg.GetURL(),
	})
}

// DeleteRoom godoc
// @Summary Delete a LiveKit room for a candidate session
// @Tags Panel
// @Produce json
// @Security BearerAuth
// @Param roomName path string true "Room name"
// @Success 200 {object} map[string]string
// @Failure 400 {object} httputil.ErrorResponse
// @Failure 401 {object} httputil.ErrorResponse
// @Failure 500 {object} httputil.ErrorResponse
// @Router /api/v1/panel/room/{roomName} [delete]
func DeleteRoom(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	_ = context.Background() // ensure context package is recognized as used
	vars := mux.Vars(r)
	roomName := vars["roomName"]

	if !isValidRoomName(roomName) {
		httputil.RespondError(w, http.StatusBadRequest, "invalid room name")
		return
	}

	if roomName == "" {
		log4v.Error("Missing room name in delete request")
		httputil.RespondError(w, http.StatusBadRequest, "Missing room name")
		return
	}

	log4v.WithField("room", roomName).Info("Deleting LiveKit room")

	err := lksdkpkg.DeleteRoom(ctx, roomName)
	if err != nil {
		log4v.WithError(err).WithField("room", roomName).Error("Failed to delete LiveKit room")
		httputil.RespondError(w, http.StatusInternalServerError, "Failed to delete room")
		return
	}

	httputil.RespondJSON(w, http.StatusOK, map[string]string{"message": "Room deleted successfully"})
}

// GetTranscript godoc
// @Summary Get the latest transcript for a room
// @Tags Panel
// @Produce json
// @Security BearerAuth
// @Param roomName path string true "Room name"
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} httputil.ErrorResponse
// @Failure 401 {object} httputil.ErrorResponse
// @Failure 404 {object} httputil.ErrorResponse
// @Failure 500 {object} httputil.ErrorResponse
// @Router /api/v1/panel/transcript/{roomName} [get]
func GetTranscript(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	vars := mux.Vars(r)
	roomName := vars["roomName"]

	if !isValidRoomName(roomName) {
		httputil.RespondError(w, http.StatusBadRequest, "invalid room name")
		return
	}

	if roomName == "" {
		httputil.RespondError(w, http.StatusBadRequest, "Missing room name")
		return
	}

	inviteCtx, ok := contextx.GetCandidateInvite(ctx)
	if !ok {
		httputil.RespondError(w, http.StatusUnauthorized, "missing invite context")
		return
	}

	inviteID, err := primitive.ObjectIDFromHex(inviteCtx.InviteID)
	if err != nil {
		httputil.RespondError(w, http.StatusUnauthorized, "invalid invite id")
		return
	}
	workspaceID, err := primitive.ObjectIDFromHex(inviteCtx.WorkspaceID)
	if err != nil {
		httputil.RespondError(w, http.StatusUnauthorized, "invalid workspace id")
		return
	}

	inv, err := candidateinvite.FindByID(ctx, inviteID, workspaceID)
	if err != nil {
		httputil.RespondError(w, http.StatusInternalServerError, "Failed to fetch invite")
		return
	}
	if inv == nil {
		httputil.RespondError(w, http.StatusNotFound, "invite not found")
		return
	}
	if inv.RoomName != "" && inv.RoomName != roomName {
		httputil.RespondError(w, http.StatusBadRequest, "room name mismatch")
		return
	}
	if inv.Transcript == "" {
		httputil.RespondError(w, http.StatusNotFound, "Transcript not available")
		return
	}

	bucket, key, err := utils.ParseS3URI(inv.Transcript)
	if err != nil {
		httputil.RespondError(w, http.StatusInternalServerError, "Invalid transcript pointer")
		return
	}
	_ = bucket
	raw, err := utils.DownloadS3Object(ctx, key, 10<<20)
	if err != nil {
		httputil.RespondError(w, http.StatusInternalServerError, "Failed to download transcript")
		return
	}

	var payload map[string]interface{}
	if err := json.Unmarshal(raw, &payload); err != nil {
		httputil.RespondError(w, http.StatusInternalServerError, "Failed to parse transcript")
		return
	}

	httputil.RespondJSON(w, http.StatusOK, payload)
}

// EvaluateTranscript godoc
// @Summary Evaluate a transcript for a room
// @Tags Panel
// @Produce json
// @Security BearerAuth
// @Param roomName path string true "Room name"
// @Success 200 {object} EvaluationResponse
// @Failure 400 {object} httputil.ErrorResponse
// @Failure 401 {object} httputil.ErrorResponse
// @Failure 404 {object} httputil.ErrorResponse
// @Failure 500 {object} httputil.ErrorResponse
// @Router /api/v1/panel/evaluate/{roomName} [post]
func EvaluateTranscript(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	vars := mux.Vars(r)
	roomName := vars["roomName"]

	log4v.WithField("method", r.Method).WithField("path", r.URL.Path).WithField("roomName", roomName).Info("EvaluateTranscript called")

	if !isValidRoomName(roomName) {
		httputil.RespondError(w, http.StatusBadRequest, "invalid room name")
		return
	}

	if roomName == "" {
		httputil.RespondError(w, http.StatusBadRequest, "Missing room name")
		return
	}

	inviteCtx, ok := contextx.GetCandidateInvite(ctx)
	if !ok {
		httputil.RespondError(w, http.StatusUnauthorized, "missing invite context")
		return
	}

	inviteID, err := primitive.ObjectIDFromHex(inviteCtx.InviteID)
	if err != nil {
		httputil.RespondError(w, http.StatusUnauthorized, "invalid invite id")
		return
	}

	workspaceID, err := primitive.ObjectIDFromHex(inviteCtx.WorkspaceID)
	if err != nil {
		httputil.RespondError(w, http.StatusUnauthorized, "invalid workspace id")
		return
	}

	testID, err := primitive.ObjectIDFromHex(inviteCtx.TestID)
	if err != nil {
		httputil.RespondError(w, http.StatusUnauthorized, "invalid test id")
		return
	}

	inv, err := candidateinvite.FindByID(ctx, inviteID, workspaceID)
	if err != nil {
		log4v.WithError(err).WithField("invite", inviteCtx.InviteID).Error("Failed to fetch invite for evaluation")
		httputil.RespondError(w, http.StatusInternalServerError, "Failed to fetch invite")
		return
	}
	if inv == nil {
		httputil.RespondError(w, http.StatusNotFound, "invite not found")
		return
	}

	effectiveRoomName := roomName
	if inv.RoomName != "" && inv.RoomName != roomName {
		log4v.WithField("invite", inviteCtx.InviteID).WithField("requested_room", roomName).WithField("stored_room", inv.RoomName).Warn("Room name mismatch for evaluation; using stored room name")
		effectiveRoomName = inv.RoomName
	}

	log4v.WithField("invite", inviteCtx.InviteID).WithField("workspace", inviteCtx.WorkspaceID).WithField("test", inviteCtx.TestID).WithField("room", effectiveRoomName).Debug("Evaluation context resolved")

	test, err := testtemplate.FindByID(ctx, testID, workspaceID)
	if err != nil {
		log4v.WithError(err).WithField("test_id", inviteCtx.TestID).Error("Failed to fetch test for evaluation")
		httputil.RespondError(w, http.StatusInternalServerError, "Failed to fetch test")
		return
	}
	if test == nil {
		httputil.RespondError(w, http.StatusNotFound, "test not found")
		return
	}

	// Idempotency: if we already have a final result, return it instead of re-evaluating.
	if inv.Status == candidateinvite.StatusFinished && inv.Result != nil {
		if !test.AllowInterviewerResult {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		if resp, ok := tryBuildEvaluationResponse(inv.Result); ok {
			httputil.RespondJSON(w, http.StatusOK, resp)
			return
		}
	}

	_ = lksdkpkg.DeleteRoom(ctx, effectiveRoomName)

	waitMax := 240
	waitDelay := 500 * time.Millisecond
	for attempt := 0; attempt < waitMax; attempt++ {
		latest, err := candidateinvite.FindByID(ctx, inviteID, workspaceID)
		if err == nil && latest != nil {
			inv = latest
		}

		if inv.Status == candidateinvite.StatusFinished && inv.Result != nil {
			if !test.AllowInterviewerResult {
				w.WriteHeader(http.StatusNoContent)
				return
			}
			if resp, ok := tryBuildEvaluationResponse(inv.Result); ok {
				httputil.RespondJSON(w, http.StatusOK, resp)
				return
			}
			httputil.RespondError(w, http.StatusInternalServerError, "Evaluation finished but result is unreadable")
			return
		}
		if inv.Status == candidateinvite.StatusFailed {
			httputil.RespondError(w, http.StatusInternalServerError, "Evaluation failed")
			return
		}
		if inv.Status == candidateinvite.StatusEvaluating && inv.Transcript != "" {
			break
		}
		time.Sleep(waitDelay)
	}

	if inv.Status != candidateinvite.StatusEvaluating || inv.Transcript == "" {
		_ = candidateinvite.UpdateResultStatusAndEvaluation(ctx, inviteID, workspaceID, map[string]interface{}{
			"error": map[string]interface{}{
				"stage":       "wait_evaluating_timeout",
				"message":     "Timed out waiting for transcript upload",
				"occurred_at": time.Now().UTC().Format(time.RFC3339),
			},
		}, candidateinvite.StatusFailed, "failed")
		httputil.RespondError(w, http.StatusGatewayTimeout, "Timed out waiting for transcript upload")
		return
	}

	acquired, err := candidateinvite.TryStartEvaluation(ctx, inviteID, workspaceID, effectiveRoomName)
	if err != nil {
		httputil.RespondError(w, http.StatusInternalServerError, "Failed to start evaluation")
		return
	}
	if !acquired {
		// Someone else is evaluating; wait for completion and return cached result.
		for attempt := 0; attempt < waitMax; attempt++ {
			latest, err := candidateinvite.FindByID(ctx, inviteID, workspaceID)
			if err == nil && latest != nil {
				inv = latest
			}
			if inv.Status == candidateinvite.StatusFinished && inv.Result != nil {
				if !test.AllowInterviewerResult {
					w.WriteHeader(http.StatusNoContent)
					return
				}
				if resp, ok := tryBuildEvaluationResponse(inv.Result); ok {
					httputil.RespondJSON(w, http.StatusOK, resp)
					return
				}
				httputil.RespondError(w, http.StatusInternalServerError, "Evaluation finished but result is unreadable")
				return
			}
			if inv.Status == candidateinvite.StatusFailed {
				httputil.RespondError(w, http.StatusInternalServerError, "Evaluation failed")
				return
			}
			time.Sleep(waitDelay)
		}
		httputil.RespondError(w, http.StatusAccepted, "Evaluation in progress; please retry")
		return
	}

	transcriptURI := inv.Transcript
	defer func() {
		if transcriptURI == "" {
			return
		}
		_ = utils.DeleteS3ObjectFromURI(ctx, transcriptURI)
		_ = candidateinvite.UpdateTranscript(ctx, inviteID, workspaceID, "")
	}()

	_, key, err := utils.ParseS3URI(transcriptURI)
	if err != nil {
		_ = candidateinvite.UpdateResultStatusAndEvaluation(ctx, inviteID, workspaceID, map[string]interface{}{
			"error": map[string]interface{}{
				"stage":       "transcript_pointer",
				"message":     err.Error(),
				"occurred_at": time.Now().UTC().Format(time.RFC3339),
			},
		}, candidateinvite.StatusFailed, "failed")
		httputil.RespondError(w, http.StatusInternalServerError, "Invalid transcript pointer")
		return
	}

	raw, err := utils.DownloadS3Object(ctx, key, 10<<20)
	if err != nil {
		_ = candidateinvite.UpdateResultStatusAndEvaluation(ctx, inviteID, workspaceID, map[string]interface{}{
			"error": map[string]interface{}{
				"stage":       "transcript_download",
				"message":     err.Error(),
				"occurred_at": time.Now().UTC().Format(time.RFC3339),
			},
		}, candidateinvite.StatusFailed, "failed")
		httputil.RespondError(w, http.StatusInternalServerError, "Failed to download transcript")
		return
	}

	var transcriptPayload struct {
		TextFormat    string                 `json:"text_format"`
		Problem       map[string]interface{} `json:"problem"`
		FinalCode     string                 `json:"final_code"`
		CodeLanguage  string                 `json:"code_language"`
	}
	if err := json.Unmarshal(raw, &transcriptPayload); err != nil {
		_ = candidateinvite.UpdateResultStatusAndEvaluation(ctx, inviteID, workspaceID, map[string]interface{}{
			"error": map[string]interface{}{
				"stage":       "transcript_parse",
				"message":     err.Error(),
				"occurred_at": time.Now().UTC().Format(time.RFC3339),
			},
		}, candidateinvite.StatusFailed, "failed")
		httputil.RespondError(w, http.StatusInternalServerError, "Failed to parse transcript")
		return
	}

	if strings.TrimSpace(transcriptPayload.TextFormat) == "" {
		_ = candidateinvite.UpdateResultStatusAndEvaluation(ctx, inviteID, workspaceID, map[string]interface{}{
			"error": map[string]interface{}{
				"stage":       "transcript",
				"message":     "Transcript missing text_format",
				"occurred_at": time.Now().UTC().Format(time.RFC3339),
			},
		}, candidateinvite.StatusFailed, "failed")
		httputil.RespondError(w, http.StatusInternalServerError, "Transcript is missing conversation text")
		return
	}

	transcriptData := &evaluation.TranscriptData{
		ConversationText: transcriptPayload.TextFormat,
		Problem:          transcriptPayload.Problem,
		FinalCode:        transcriptPayload.FinalCode,
		CodeLanguage:     transcriptPayload.CodeLanguage,
	}

	cfg, err := testconfig.FindByWorkspaceID(ctx, workspaceID)
	if err != nil {
		log4v.WithError(err).WithField("workspace_id", inviteCtx.WorkspaceID).Error("Failed to fetch test config")
		httputil.RespondError(w, http.StatusInternalServerError, "Failed to fetch test config")
		return
	}

	criteria := utils.BuildEvaluationCriteria(test, cfg)
	if len(criteria) == 0 {
		log4v.WithField("test_id", inviteCtx.TestID).Error("No scoring criteria configured for test")
		httputil.RespondError(w, http.StatusBadRequest, "No scoring criteria configured for test")
		return
	}

	evaluator := evaluation.NewEvaluator()
	if !evaluator.IsAvailable() {
		_ = candidateinvite.UpdateResultStatusAndEvaluation(ctx, inviteID, workspaceID, map[string]interface{}{
			"error": map[string]interface{}{
				"stage":       "evaluation",
				"message":     "Evaluation service not available (OpenAI not configured)",
				"occurred_at": time.Now().UTC().Format(time.RFC3339),
			},
		}, candidateinvite.StatusFailed, "failed")
		httputil.RespondError(w, http.StatusServiceUnavailable, "Evaluation service not available (OpenAI not configured)")
		return
	}

	var result *evaluation.EvaluationResult
	var evalErr error
	for attempt := 1; attempt <= 3; attempt++ {
		result, evalErr = evaluator.Evaluate(ctx, transcriptData, criteria)
		if evalErr == nil {
			break
		}
		log4v.WithError(evalErr).WithField("room", roomName).WithField("attempt", attempt).Warn("Evaluation attempt failed")
	}
	if evalErr != nil {
		log4v.WithError(evalErr).WithField("room", effectiveRoomName).Error("Failed to evaluate transcript")
		_ = candidateinvite.UpdateResultStatusAndEvaluation(ctx, inviteID, workspaceID, map[string]interface{}{
			"error": map[string]interface{}{
				"stage":       "evaluation",
				"message":     evalErr.Error(),
				"attempts":    3,
				"occurred_at": time.Now().UTC().Format(time.RFC3339),
			},
		}, candidateinvite.StatusFailed, "failed")
		httputil.RespondError(w, http.StatusInternalServerError, fmt.Sprintf("Failed to evaluate transcript: %v", evalErr))
		return
	}

	overallScore := utils.ComputeOverallScore(result.Criteria)
	responseCriteria := mergeCriteriaWithScores(criteria, result.Criteria)
	storedResult := map[string]interface{}{
		"criteria":      responseCriteria,
		"summary":       result.Summary,
		"overall_score": overallScore,
	}

	if err := candidateinvite.UpdateResultStatusAndEvaluation(ctx, inviteID, workspaceID, storedResult, candidateinvite.StatusFinished, "succeeded"); err != nil {
		log4v.WithError(err).WithField("invite", inviteCtx.InviteID).Error("Failed to store evaluation result")
	}

	if !test.AllowInterviewerResult {
		w.WriteHeader(http.StatusNoContent)
		return
	}

	httputil.RespondJSON(w, http.StatusOK, EvaluationResponse{
		Criteria:     responseCriteria,
		Summary:      result.Summary,
		OverallScore: overallScore,
	})
}

// RunCode godoc
// @Summary Run code in a sandboxed runtime
// @Tags Panel
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param payload body RunCodeRequest true "Code execution payload"
// @Success 200 {object} RunCodeResponse
// @Failure 400 {object} httputil.ErrorResponse
// @Failure 401 {object} httputil.ErrorResponse
// @Failure 500 {object} httputil.ErrorResponse
// @Router /api/v1/panel/run [post]
func RunCode(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	var req RunCodeRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		log4v.WithError(err).Error("Failed to decode run code request")
		httputil.RespondError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	if req.Code == "" {
		httputil.RespondError(w, http.StatusBadRequest, "Code is required")
		return
	}

	if len(req.Code) > 8000 {
		httputil.RespondError(w, http.StatusBadRequest, "Code is too long")
		return
	}

	if req.Language == "" {
		req.Language = "python"
	}

	hasDangerous, keyword := utils.ContainsDangerousKeyword(req.Code)
	if hasDangerous {
		log4v.WithField("keyword", keyword).WithField("language", req.Language).Warn("Dangerous keyword detected in code")
		httputil.RespondJSON(w, http.StatusBadRequest, RunCodeResponse{
			Success: false,
			Output:  "",
			Error:   fmt.Sprintf("Code execution blocked: dangerous keyword '%s' detected. For security reasons, certain operations are not allowed.", keyword),
		})
		return
	}

	var cmd *exec.Cmd
	var output []byte
	var execErr error

	switch strings.ToLower(req.Language) {
	case "python", "py":
		cmd = exec.CommandContext(ctx, "python3", "-c", req.Code)
	default:
		httputil.RespondError(w, http.StatusBadRequest, fmt.Sprintf("Language '%s' is not supported yet", req.Language))
		return
	}

	output, execErr = cmd.CombinedOutput()
	outputStr := strings.TrimSpace(string(output))

	if execErr != nil {
		exitError, ok := execErr.(*exec.ExitError)
		if ok && exitError.ExitCode() != 0 {
			log4v.WithError(execErr).WithField("language", req.Language).Debug("Code execution failed")
			httputil.RespondJSON(w, http.StatusOK, RunCodeResponse{
				Success: false,
				Output:  "",
				Error:   outputStr,
			})
			return
		}
		log4v.WithError(execErr).WithField("language", req.Language).Error("Failed to execute code")
		httputil.RespondJSON(w, http.StatusInternalServerError, RunCodeResponse{
			Success: false,
			Output:  "",
			Error:   fmt.Sprintf("Execution error: %v", execErr),
		})
		return
	}

	log4v.WithField("language", req.Language).Debug("Code executed successfully")
	httputil.RespondJSON(w, http.StatusOK, RunCodeResponse{
		Success: true,
		Output:  outputStr,
		Error:   "",
	})
}

func convertToJoinProblem(p *problem.Problem) JoinProblem {
	samples := make([]JoinProblemSample, 0, len(p.Samples))
	for _, s := range p.Samples {
		samples = append(samples, JoinProblemSample{
			Input:  s.Input,
			Output: s.Output,
		})
	}

	return JoinProblem{
		ID:               p.ID.Hex(),
		Title:            p.Title,
		Difficulty:       p.Difficulty,
		TimeLimitMinutes: p.TimeLimit,
		Description:      p.Description,
		InputSpec:        p.InputSpec,
		OutputSpec:       p.OutputSpec,
		Constraints:      p.Constraints,
		Tags:             p.Tags,
		Samples:          samples,
	}
}

var roomNamePattern = regexp.MustCompile(`^[a-zA-Z0-9._-]{3,64}$`)

func isValidRoomName(name string) bool {
	if name == "" {
		return false
	}
	return roomNamePattern.MatchString(name)
}
