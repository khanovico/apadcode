package panel

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os/exec"
	"regexp"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/gorilla/mux"
	"github.com/livekit/protocol/livekit"
	amqp "github.com/rabbitmq/amqp091-go"
	"go.mongodb.org/mongo-driver/bson/primitive"

	"github.com/apadlab/portal-backend/models/candidatefeedback"
	"github.com/apadlab/portal-backend/models/candidateinvite"
	"github.com/apadlab/portal-backend/models/problem"
	"github.com/apadlab/portal-backend/models/testconfig"
	"github.com/apadlab/portal-backend/models/testtemplate"
	"github.com/apadlab/portal-backend/pkg/contextx"
	httputil "github.com/apadlab/portal-backend/pkg/http"
	lksdkpkg "github.com/apadlab/portal-backend/pkg/livekit"
	"github.com/apadlab/portal-backend/pkg/log4v"
	"github.com/apadlab/portal-backend/pkg/rmq"
	"github.com/apadlab/portal-backend/pkg/slack"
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

	inv, err := candidateinvite.FindByID(ctx, inviteID, workspaceID)
	if err != nil {
		log4v.WithError(err).WithField("invite", inviteCtx.InviteID).Error("Failed to fetch invite for join")
		httputil.RespondError(w, http.StatusInternalServerError, "Failed to fetch invite")
		return
	}
	if inv == nil {
		httputil.RespondError(w, http.StatusNotFound, "invite not found")
		return
	}
	if strings.TrimSpace(inv.Status) != candidateinvite.StatusPending {
		httputil.RespondError(w, http.StatusForbidden, "invite is not joinable")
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

	started, err := candidateinvite.TryMarkInProgressFromPending(ctx, inviteID, workspaceID)
	if err != nil {
		log4v.WithError(err).WithField("invite", inviteCtx.InviteID).Error("Failed to transition invite to in_progress")
		httputil.RespondError(w, http.StatusInternalServerError, "Failed to prepare interview session")
		return
	}
	if !started {
		httputil.RespondError(w, http.StatusForbidden, "invite is not joinable")
		return
	}

	metadata, err := buildJoinRoomMetadata(ctx, workspaceID, test, problemID, inviteID)
	if err != nil {
		if errors.Is(err, errProblemNotFound) {
			httputil.RespondError(w, http.StatusNotFound, "Problem not found")
			return
		}
		log4v.WithError(err).WithField("test_id", testID.Hex()).Error("Failed to build room metadata")
		httputil.RespondError(w, http.StatusInternalServerError, "Failed to build room metadata")
		return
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
		if rollbackErr := candidateinvite.UpdateStatus(ctx, inviteID, workspaceID, candidateinvite.StatusPending); rollbackErr != nil {
			log4v.WithError(rollbackErr).WithField("invite", inviteCtx.InviteID).Warn("Failed to roll back invite status after room creation failure")
		}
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

// UpdateRoomProblem godoc
// @Summary Update the active problem metadata for a LiveKit room
// @Tags Panel
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param roomName path string true "Room name"
// @Param payload body UpdateRoomProblemRequest true "Active problem update"
// @Success 200 {object} map[string]string
// @Failure 400 {object} httputil.ErrorResponse
// @Failure 401 {object} httputil.ErrorResponse
// @Failure 404 {object} httputil.ErrorResponse
// @Failure 500 {object} httputil.ErrorResponse
// @Router /api/v1/panel/room/{roomName}/problem [post]
func UpdateRoomProblem(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	inviteCtx, ok := contextx.GetCandidateInvite(ctx)
	if !ok {
		httputil.RespondError(w, http.StatusUnauthorized, "missing invite context")
		return
	}

	vars := mux.Vars(r)
	roomName := vars["roomName"]
	if !isValidRoomName(roomName) {
		httputil.RespondError(w, http.StatusBadRequest, "invalid room name")
		return
	}

	var req UpdateRoomProblemRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		log4v.WithError(err).Error("Failed to decode update room problem request")
		httputil.RespondError(w, http.StatusBadRequest, "Invalid request body")
		return
	}
	if req.ProblemID == "" {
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
	inviteID, err := primitive.ObjectIDFromHex(inviteCtx.InviteID)
	if err != nil {
		httputil.RespondError(w, http.StatusUnauthorized, "invalid invite id")
		return
	}
	problemID, err := primitive.ObjectIDFromHex(req.ProblemID)
	if err != nil {
		httputil.RespondError(w, http.StatusBadRequest, "Invalid problem_id format")
		return
	}

	test, err := testtemplate.FindByID(ctx, testID, workspaceID)
	if err != nil {
		log4v.WithError(err).Error("Failed to fetch test")
		httputil.RespondError(w, http.StatusInternalServerError, "Failed to fetch test")
		return
	}
	if test == nil {
		httputil.RespondError(w, http.StatusNotFound, "test not found")
		return
	}

	metadata, err := buildActiveProblemMetadata(ctx, workspaceID, test, problemID, inviteID)
	if err != nil {
		if errors.Is(err, errProblemNotFound) {
			httputil.RespondError(w, http.StatusNotFound, "Problem not found")
			return
		}
		log4v.WithError(err).WithField("room", roomName).Error("Failed to build room metadata")
		httputil.RespondError(w, http.StatusInternalServerError, "Failed to build room metadata")
		return
	}

	payload, err := json.Marshal(metadata)
	if err != nil {
		log4v.WithError(err).WithField("room", roomName).Error("Failed to marshal room metadata")
		httputil.RespondError(w, http.StatusInternalServerError, "Failed to serialize room metadata")
		return
	}

	if err := lksdkpkg.UpdateRoomMetadata(ctx, roomName, string(payload)); err != nil {
		httputil.RespondError(w, http.StatusInternalServerError, "Failed to update room metadata")
		return
	}

	httputil.RespondJSON(w, http.StatusOK, map[string]string{"message": "Room metadata updated"})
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
// @Summary Request evaluation for a room transcript
// @Tags Panel
// @Produce json
// @Security BearerAuth
// @Param roomName path string true "Room name"
// @Success 200 {object} EvaluationQueuedResponse
// @Success 202 {object} EvaluationQueuedResponse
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
	notifyInterviewFinishedToSlack(ctx, inviteCtx, inv, workspaceID, effectiveRoomName)

	if inv.Status == candidateinvite.StatusFinished && inv.Result != nil {
		httputil.RespondJSON(w, http.StatusOK, EvaluationQueuedResponse{Status: candidateinvite.StatusFinished})
		return
	}
	if inv.Status == candidateinvite.StatusFailed || inv.EvaluationStatus == candidateinvite.EvaluationStatusFailed {
		httputil.RespondJSON(w, http.StatusOK, EvaluationQueuedResponse{Status: candidateinvite.StatusFailed})
		return
	}

	if inv.EvaluationStatus == candidateinvite.EvaluationStatusQueued || inv.EvaluationStatus == candidateinvite.EvaluationStatusRunning {
		httputil.RespondJSON(w, http.StatusAccepted, EvaluationQueuedResponse{Status: inv.EvaluationStatus})
		return
	}
	if inv.Status == candidateinvite.StatusEvaluating {
		httputil.RespondJSON(w, http.StatusAccepted, EvaluationQueuedResponse{Status: candidateinvite.StatusEvaluating})
		return
	}

	_ = lksdkpkg.DeleteRoom(ctx, effectiveRoomName)

	if err := candidateinvite.UpdateStatus(ctx, inviteID, workspaceID, candidateinvite.StatusEvaluating); err != nil {
		log4v.WithError(err).WithField("invite", inviteCtx.InviteID).Error("Failed to update invite status to evaluating")
		httputil.RespondError(w, http.StatusInternalServerError, "could not queue evaluation")
		return
	}
	if inv.Transcript == "" {
		log4v.WithField("invite", inviteCtx.InviteID).Warn("Transcript not ready when evaluation queued")
	}

	httputil.RespondJSON(w, http.StatusAccepted, EvaluationQueuedResponse{Status: candidateinvite.StatusEvaluating})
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
	ctx, cancel := context.WithTimeout(r.Context(), 20*time.Second)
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
	if req.ProblemID == "" {
		httputil.RespondError(w, http.StatusBadRequest, "problem_id is required")
		return
	}

	if len(req.Code) > 8000 {
		httputil.RespondError(w, http.StatusBadRequest, "Code is too long")
		return
	}

	req.Language = strings.TrimSpace(strings.ToLower(req.Language))
	if req.Language == "" {
		req.Language = "python"
	}

	inviteCtx, ok := contextx.GetCandidateInvite(ctx)
	if !ok {
		httputil.RespondError(w, http.StatusUnauthorized, "missing invite context")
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
	inviteID, err := primitive.ObjectIDFromHex(inviteCtx.InviteID)
	if err != nil {
		httputil.RespondError(w, http.StatusUnauthorized, "invalid invite id")
		return
	}
	problemID, err := primitive.ObjectIDFromHex(req.ProblemID)
	if err != nil {
		httputil.RespondError(w, http.StatusBadRequest, "invalid problem_id format")
		return
	}

	test, err := testtemplate.FindByID(ctx, testID, workspaceID)
	if err != nil {
		log4v.WithError(err).Error("Failed to fetch test for run code")
		httputil.RespondError(w, http.StatusInternalServerError, "Failed to fetch test")
		return
	}
	if test == nil || !containsProblemID(test.ProblemIDs, problemID) {
		httputil.RespondError(w, http.StatusNotFound, "problem not found")
		return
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

	startTime := time.Now()
	cmd, statusCode, buildErr := buildCodeExecutionCommand(ctx, req.Language, req.Code)
	if buildErr != nil {
		if statusCode >= 500 {
			log4v.WithError(buildErr).WithField("language", req.Language).Error("Code runtime unavailable")
		}
		httputil.RespondError(w, statusCode, buildErr.Error())
		return
	}

	var output []byte
	var execErr error

	output, execErr = cmd.CombinedOutput()
	outputStr := strings.TrimSpace(string(output))

	if execErr != nil {
		exitError, ok := execErr.(*exec.ExitError)
		if ok && exitError.ExitCode() != 0 {
			log4v.WithError(execErr).WithField("language", req.Language).Debug("Code execution failed")
			execDurationMs := float64(time.Since(startTime).Milliseconds())
			publishCodeRunEvent(ctx, codeRunEvent{
				WorkspaceID:      workspaceID.Hex(),
				SessionID:        inviteID.Hex(),
				TestID:           testID.Hex(),
				ProblemID:        problemID.Hex(),
				Language:         req.Language,
				Code:             req.Code,
				Success:          false,
				Output:           "",
				Error:            outputStr,
				ExecutionTimeMs:  execDurationMs,
				TimestampUTC:     time.Now().UTC().Format(time.RFC3339),
			})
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
	execDurationMs := float64(time.Since(startTime).Milliseconds())
	publishCodeRunEvent(ctx, codeRunEvent{
		WorkspaceID:      workspaceID.Hex(),
		SessionID:        inviteID.Hex(),
		TestID:           testID.Hex(),
		ProblemID:        problemID.Hex(),
		Language:         req.Language,
		Code:             req.Code,
		Success:          true,
		Output:           outputStr,
		Error:            "",
		ExecutionTimeMs:  execDurationMs,
		TimestampUTC:     time.Now().UTC().Format(time.RFC3339),
	})
	httputil.RespondJSON(w, http.StatusOK, RunCodeResponse{
		Success: true,
		Output:  outputStr,
		Error:   "",
	})
}

// SubmitExperienceFeedback godoc
// @Summary Submit candidate interview experience feedback
// @Tags Panel
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param payload body SubmitExperienceFeedbackRequest true "Feedback payload"
// @Success 200 {object} SubmitExperienceFeedbackResponse
// @Failure 400 {object} httputil.ErrorResponse
// @Failure 401 {object} httputil.ErrorResponse
// @Failure 404 {object} httputil.ErrorResponse
// @Failure 500 {object} httputil.ErrorResponse
// @Router /api/v1/panel/feedback [post]
func SubmitExperienceFeedback(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	inviteCtx, ok := contextx.GetCandidateInvite(ctx)
	if !ok {
		httputil.RespondError(w, http.StatusUnauthorized, "missing invite context")
		return
	}

	workspaceID, err := primitive.ObjectIDFromHex(inviteCtx.WorkspaceID)
	if err != nil {
		httputil.RespondError(w, http.StatusUnauthorized, "invalid workspace id")
		return
	}
	inviteID, err := primitive.ObjectIDFromHex(inviteCtx.InviteID)
	if err != nil {
		httputil.RespondError(w, http.StatusUnauthorized, "invalid invite id")
		return
	}

	var req SubmitExperienceFeedbackRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httputil.RespondError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if req.Stars < 1 || req.Stars > 5 {
		httputil.RespondError(w, http.StatusBadRequest, "stars must be between 1 and 5")
		return
	}
	comment := strings.TrimSpace(req.Comment)
	if len(comment) > 2000 {
		httputil.RespondError(w, http.StatusBadRequest, "comment must be 2000 characters or fewer")
		return
	}

	inv, err := candidateinvite.FindByID(ctx, inviteID, workspaceID)
	if err != nil {
		log4v.WithError(err).WithField("invite_id", inviteID.Hex()).Error("Failed to load candidate invite for feedback")
		httputil.RespondError(w, http.StatusInternalServerError, "failed to validate invite")
		return
	}
	if inv == nil {
		httputil.RespondError(w, http.StatusNotFound, "invite not found")
		return
	}

	feedback, err := candidatefeedback.UpsertByInvite(ctx, candidatefeedback.UpsertInput{
		WorkspaceID:       workspaceID,
		CandidateInviteID: inviteID,
		FromName:          strings.TrimSpace(inviteCtx.CandidateName),
		FromEmail:         strings.TrimSpace(inv.CandidateEmail),
		Stars:             req.Stars,
		Comment:           comment,
	})
	if err != nil {
		log4v.WithError(err).WithField("invite_id", inviteID.Hex()).Error("Failed to upsert candidate feedback")
		httputil.RespondError(w, http.StatusInternalServerError, "failed to save feedback")
		return
	}

	httputil.RespondJSON(w, http.StatusOK, SubmitExperienceFeedbackResponse{
		Message:    "feedback saved",
		FeedbackID: feedback.ID.Hex(),
	})
}

func buildCodeExecutionCommand(ctx context.Context, language, code string) (*exec.Cmd, int, error) {
	switch language {
	case "python", "py":
		pythonRuntime, ok := firstAvailableCommand("python3", "python")
		if !ok {
			return nil, http.StatusInternalServerError, fmt.Errorf("python runtime is unavailable on server")
		}
		return exec.CommandContext(ctx, pythonRuntime, "-c", code), http.StatusOK, nil
	case "javascript", "js":
		nodeRuntime, ok := firstAvailableCommand("node")
		if !ok {
			return nil, http.StatusInternalServerError, fmt.Errorf("javascript runtime is unavailable on server")
		}
		return exec.CommandContext(ctx, nodeRuntime, "-e", code), http.StatusOK, nil
	case "typescript", "ts":
		if tsxRuntime, ok := firstAvailableCommand("tsx"); ok {
			return exec.CommandContext(ctx, tsxRuntime, "-e", code), http.StatusOK, nil
		}
		if tsNodeRuntime, ok := firstAvailableCommand("ts-node"); ok {
			return exec.CommandContext(ctx, tsNodeRuntime, "--transpile-only", "-e", code), http.StatusOK, nil
		}
		if bunRuntime, ok := firstAvailableCommand("bun"); ok {
			return exec.CommandContext(ctx, bunRuntime, "-e", code), http.StatusOK, nil
		}
		if nodeRuntime, ok := firstAvailableCommand("node"); ok {
			if supportsNodeStripTypes(nodeRuntime) {
				return exec.CommandContext(ctx, nodeRuntime, "--experimental-strip-types", "-e", code), http.StatusOK, nil
			}
		}
		if npxRuntime, ok := firstAvailableCommand("npx"); ok {
			return exec.CommandContext(ctx, npxRuntime, "--yes", "tsx", "-e", code), http.StatusOK, nil
		}
		return nil, http.StatusInternalServerError, fmt.Errorf(
			"typescript runtime is unavailable on server (install tsx, ts-node, bun, or node with strip-types support)",
		)
	default:
		return nil, http.StatusBadRequest, fmt.Errorf("language '%s' is not supported yet", language)
	}
}

func firstAvailableCommand(candidates ...string) (string, bool) {
	for _, candidate := range candidates {
		if runtimePath, err := exec.LookPath(candidate); err == nil {
			return runtimePath, true
		}
	}
	return "", false
}

var stripTypesSupportCache sync.Map

func supportsNodeStripTypes(nodeRuntime string) bool {
	if cached, ok := stripTypesSupportCache.Load(nodeRuntime); ok {
		supported, typeOK := cached.(bool)
		if typeOK {
			return supported
		}
	}

	probeCtx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	probeErr := exec.CommandContext(probeCtx, nodeRuntime, "--experimental-strip-types", "-e", "0").Run()
	supported := probeErr == nil
	stripTypesSupportCache.Store(nodeRuntime, supported)
	return supported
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

var errProblemNotFound = errors.New("problem not found")

const codeRunExchange = "portal.code_runs"

type codeRunEvent struct {
	WorkspaceID     string  `json:"workspace_id"`
	SessionID       string  `json:"session_id"`
	TestID          string  `json:"test_id"`
	ProblemID       string  `json:"problem_id"`
	Language        string  `json:"language"`
	Code            string  `json:"code"`
	Success         bool    `json:"success"`
	Output          string  `json:"output"`
	Error           string  `json:"error"`
	ExecutionTimeMs float64 `json:"execution_time_ms"`
	TimestampUTC    string  `json:"timestamp_utc"`
}

func publishCodeRunEvent(ctx context.Context, event codeRunEvent) {
	if !rmq.IsConnected() {
		return
	}
	body, err := json.Marshal(event)
	if err != nil {
		log4v.WithError(err).Error("Failed to marshal code run event")
		return
	}
	routingKey := fmt.Sprintf("workspace.%s.session.%s", event.WorkspaceID, event.SessionID)
	ch, err := rmq.GetChannel()
	if err != nil {
		log4v.WithError(err).Error("Failed to open RMQ channel for code run event")
		return
	}
	defer rmq.CloseChannel(ch)

	if err := rmq.DeclareExchange(ch, codeRunExchange, "topic", true, false, false, false, nil); err != nil {
		log4v.WithError(err).Error("Failed to declare code run exchange")
		return
	}

	err = ch.PublishWithContext(
		ctx,
		codeRunExchange,
		routingKey,
		false,
		false,
		amqp.Publishing{
			ContentType:  "application/json",
			DeliveryMode: amqp.Persistent,
			Timestamp:    time.Now(),
			Body:         body,
		},
	)
	if err != nil {
		log4v.WithError(err).Error("Failed to publish code run event")
	}
}

func buildJoinRoomMetadata(
	ctx context.Context,
	workspaceID primitive.ObjectID,
	test *testtemplate.TestTemplate,
	activeProblemID primitive.ObjectID,
	inviteID primitive.ObjectID,
) (JoinRoomMetadata, error) {
	if test == nil {
		return JoinRoomMetadata{}, errors.New("test is required")
	}
	if !containsProblemID(test.ProblemIDs, activeProblemID) {
		return JoinRoomMetadata{}, errProblemNotFound
	}

	scoringCriteria := resolveScoringCriteria(ctx, workspaceID, test)
	lookup, problemSummaries, err := loadTestProblems(ctx, workspaceID, test)
	if err != nil {
		return JoinRoomMetadata{}, err
	}

	selected, ok := lookup[activeProblemID]
	if !ok {
		return JoinRoomMetadata{}, errProblemNotFound
	}

	apiProblem := convertToJoinProblem(&selected)
	return JoinRoomMetadata{
		JoinProblem:       apiProblem,
		WorkspaceID:       workspaceID.Hex(),
		InviteID:          inviteID.Hex(),
		TestID:            test.ID.Hex(),
		ActiveProblemID:   activeProblemID.Hex(),
		Problems:          problemSummaries,
		ScoringCriterias:  scoringCriteria,
	}, nil
}

func buildActiveProblemMetadata(
	ctx context.Context,
	workspaceID primitive.ObjectID,
	test *testtemplate.TestTemplate,
	activeProblemID primitive.ObjectID,
	inviteID primitive.ObjectID,
) (RoomActiveProblemMetadata, error) {
	if test == nil {
		return RoomActiveProblemMetadata{}, errors.New("test is required")
	}
	if !containsProblemID(test.ProblemIDs, activeProblemID) {
		return RoomActiveProblemMetadata{}, errProblemNotFound
	}
	scoringCriteria := resolveScoringCriteria(ctx, workspaceID, test)
	lookup, problemSummaries, err := loadTestProblems(ctx, workspaceID, test)
	if err != nil {
		return RoomActiveProblemMetadata{}, err
	}
	selected, ok := lookup[activeProblemID]
	if !ok {
		return RoomActiveProblemMetadata{}, errProblemNotFound
	}
	apiProblem := convertToJoinProblem(&selected)
	return RoomActiveProblemMetadata{
		JoinProblem:      apiProblem,
		WorkspaceID:      workspaceID.Hex(),
		InviteID:         inviteID.Hex(),
		TestID:           test.ID.Hex(),
		ActiveProblemID:  activeProblemID.Hex(),
		Problems:         problemSummaries,
		ScoringCriterias: scoringCriteria,
	}, nil
}

func containsProblemID(ids []primitive.ObjectID, target primitive.ObjectID) bool {
	for _, id := range ids {
		if id == target {
			return true
		}
	}
	return false
}

func loadTestProblems(
	ctx context.Context,
	workspaceID primitive.ObjectID,
	test *testtemplate.TestTemplate,
) (map[primitive.ObjectID]problem.Problem, []JoinRoomProblemSummary, error) {
	if test == nil {
		return nil, nil, errors.New("test is required")
	}
	problems, err := problem.FindByIDs(ctx, test.ProblemIDs, workspaceID)
	if err != nil {
		return nil, nil, err
	}
	lookup := make(map[primitive.ObjectID]problem.Problem, len(problems))
	for _, item := range problems {
		lookup[item.ID] = item
	}

	problemSummaries := make([]JoinRoomProblemSummary, 0, len(test.ProblemIDs))
	for _, id := range test.ProblemIDs {
		p, found := lookup[id]
		if !found {
			log4v.WithField("problem_id", id.Hex()).Warn("Problem missing from test metadata")
			continue
		}
		problemSummaries = append(problemSummaries, JoinRoomProblemSummary{
			ID:               p.ID.Hex(),
			TimeLimitMinutes: p.TimeLimit,
		})
	}
	return lookup, problemSummaries, nil
}

func resolveScoringCriteria(
	ctx context.Context,
	workspaceID primitive.ObjectID,
	test *testtemplate.TestTemplate,
) []string {
	if test == nil || len(test.ScoringCriteriaIDs) == 0 {
		return nil
	}
	cfg, err := testconfig.FindByWorkspaceID(ctx, workspaceID)
	if err != nil {
		log4v.WithError(err).
			WithField("workspace_id", workspaceID.Hex()).
			Warn("Failed to load test config for scoring criteria")
		return nil
	}
	if cfg == nil {
		log4v.WithField("workspace_id", workspaceID.Hex()).
			Warn("Test config not found for scoring criteria")
		return nil
	}
	if len(cfg.ScoringCriteria) == 0 {
		return nil
	}

	criteriaByID := make(map[primitive.ObjectID]string, len(cfg.ScoringCriteria))
	for _, item := range cfg.ScoringCriteria {
		if name := strings.TrimSpace(item.Name); name != "" {
			criteriaByID[item.ID] = name
		}
	}

	resolved := make([]string, 0, len(test.ScoringCriteriaIDs))
	for _, id := range test.ScoringCriteriaIDs {
		if name, ok := criteriaByID[id]; ok {
			resolved = append(resolved, name)
		}
	}
	if len(resolved) == 0 {
		log4v.WithField("test_id", test.ID.Hex()).
			Warn("No scoring criteria resolved for test")
	}
	return resolved
}

var roomNamePattern = regexp.MustCompile(`^[a-zA-Z0-9._-]{3,64}$`)

func isValidRoomName(name string) bool {
	if name == "" {
		return false
	}
	return roomNamePattern.MatchString(name)
}

func notifyInterviewFinishedToSlack(
	ctx context.Context,
	inviteCtx contextx.CandidateInviteContext,
	inv *candidateinvite.CandidateInvite,
	workspaceID primitive.ObjectID,
	roomName string,
) {
	notifier, err := slack.NewNotifierFromEnv()
	if err != nil {
		log4v.WithError(err).WithField("invite", inv.ID.Hex()).Warn("Slack notifier unavailable")
		return
	}

	testName := ""
	testID := inv.TestID.Hex()
	test, testErr := testtemplate.FindByID(ctx, inv.TestID, workspaceID)
	if testErr != nil {
		log4v.WithError(testErr).WithField("test_id", testID).Warn("Failed to resolve test name for interview finished notification")
	} else if test != nil {
		testName = test.Name
	}

	notifyCtx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	if err := notifier.SendInterviewFinished(notifyCtx, slack.InterviewFinishedMessage{
		WorkspaceID:    workspaceID.Hex(),
		InviteID:       inv.ID.Hex(),
		TestID:         testID,
		TestName:       testName,
		RoomName:       roomName,
		CandidateName:  strings.TrimSpace(inviteCtx.CandidateName),
		CandidateEmail: inv.CandidateEmail,
		FinishedAt:     time.Now().UTC(),
	}); err != nil {
		log4v.WithError(err).WithField("invite", inv.ID.Hex()).Warn("Failed to send interview finished Slack notification")
	}
}
