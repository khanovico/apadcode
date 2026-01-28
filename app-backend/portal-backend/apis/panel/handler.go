package panel

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"os/exec"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/gorilla/mux"
	"github.com/livekit/protocol/livekit"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	mongodriver "go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"

	"github.com/apadlab/portal-backend/models/candidateinvite"
	"github.com/apadlab/portal-backend/models/problem"
	"github.com/apadlab/portal-backend/models/testconfig"
	"github.com/apadlab/portal-backend/models/testtemplate"
	"github.com/apadlab/portal-backend/pkg/contextx"
	"github.com/apadlab/portal-backend/pkg/evaluation"
	httputil "github.com/apadlab/portal-backend/pkg/http"
	lksdkpkg "github.com/apadlab/portal-backend/pkg/livekit"
	"github.com/apadlab/portal-backend/pkg/log4v"
	"github.com/apadlab/portal-backend/pkg/mongo"
	"github.com/apadlab/portal-backend/pkg/s3"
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
	problemJSON, err := json.Marshal(apiProblem)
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

	db := mongo.GetDatabase()
	collection := db.Collection("transcripts")

	var transcript bson.M
	err := collection.FindOne(
		ctx,
		bson.M{"room_name": roomName},
		options.FindOne().SetSort(bson.M{"saved_at": -1}),
	).Decode(&transcript)

	if err == mongodriver.ErrNoDocuments {
		httputil.RespondError(w, http.StatusNotFound, "Transcript not found")
		return
	}
	if err != nil {
		log4v.WithError(err).WithField("room", roomName).Error("Failed to retrieve transcript")
		httputil.RespondError(w, http.StatusInternalServerError, "Failed to retrieve transcript")
		return
	}

	delete(transcript, "_id")
	httputil.RespondJSON(w, http.StatusOK, transcript)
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

	// If we already failed, avoid re-running evaluation by default.
	if inv.Status == candidateinvite.StatusFailed && inv.Result != nil {
		stage := ""
		if rawErr, ok := inv.Result["error"]; ok {
			if m, ok := rawErr.(map[string]interface{}); ok {
				stage = toString(m["stage"])
			}
		}
		// "transcript_not_found" is often a timing race; allow retry on subsequent calls.
		if stage != "transcript_not_found" {
			if !test.AllowInterviewerResult {
				w.WriteHeader(http.StatusNoContent)
				return
			}
			msg := "Evaluation previously failed"
			if stage != "" {
				msg = fmt.Sprintf("Evaluation previously failed (%s)", stage)
			}
			httputil.RespondError(w, http.StatusInternalServerError, msg)
			return
		}
		if !test.AllowInterviewerResult {
			w.WriteHeader(http.StatusNoContent)
			return
		}
	}

	_ = lksdkpkg.DeleteRoom(ctx, roomName)

	db := mongo.GetDatabase()
	collection := db.Collection("transcripts")

	var transcript bson.M
	maxAttempts := 120
	delay := 500 * time.Millisecond
	foundFromMongo := false
	transcriptText := ""

	for attempt := 0; attempt < maxAttempts; attempt++ {
		err := collection.FindOne(
			ctx,
			bson.M{"room_name": roomName},
			options.FindOne().SetSort(bson.M{"saved_at": -1}),
		).Decode(&transcript)

		if err == nil {
			log4v.WithField("room", roomName).WithField("attempt", attempt+1).Info("Transcript found")
			foundFromMongo = true
			break
		}

		if err != mongodriver.ErrNoDocuments {
			log4v.WithError(err).WithField("room", roomName).Error("Failed to retrieve transcript")
			httputil.RespondError(w, http.StatusInternalServerError, "Failed to retrieve transcript")
			return
		}

		if attempt < maxAttempts-1 {
			log4v.WithField("room", roomName).WithField("attempt", attempt+1).Debug("Transcript not found yet, waiting...")
			time.Sleep(delay)
		} else {
			if inv.Transcript != "" {
				if text, err := downloadTranscriptTextFromS3(ctx, inv.Transcript); err == nil && strings.TrimSpace(text) != "" {
					log4v.WithField("room", roomName).Info("Transcript loaded from S3 pointer")
					transcriptText = text
					break
				} else if err != nil {
					log4v.WithError(err).WithField("room", roomName).Warn("Failed to load transcript from S3 pointer")
				}
			}
			log4v.WithField("room", roomName).Error("Transcript not found after all retry attempts")
			_ = candidateinvite.UpdateResultAndStatus(ctx, inviteID, workspaceID, map[string]interface{}{
				"error": map[string]interface{}{
					"stage":       "transcript_not_found",
					"message":     "Transcript not found after waiting",
					"occurred_at": time.Now().UTC().Format(time.RFC3339),
				},
			}, candidateinvite.StatusFailed)
			httputil.RespondError(w, http.StatusNotFound, "Transcript not found - it may not have been saved yet. Please try again in a moment.")
			return
		}
	}

	if transcriptText == "" && foundFromMongo {
		transcriptText = getStringFromMap(transcript, "text_format")
	}
	if strings.TrimSpace(transcriptText) == "" {
		_ = candidateinvite.UpdateResultAndStatus(ctx, inviteID, workspaceID, map[string]interface{}{
			"error": map[string]interface{}{
				"stage":       "transcript",
				"message":     "Transcript missing text_format",
				"occurred_at": time.Now().UTC().Format(time.RFC3339),
			},
		}, candidateinvite.StatusFailed)
		httputil.RespondError(w, http.StatusInternalServerError, "Transcript is missing conversation text")
		return
	}

	if foundFromMongo && inv.Transcript == "" {
		transcriptKey, err := persistTranscriptToS3(ctx, workspaceID.Hex(), inviteID.Hex(), roomName, transcriptText)
		if err != nil {
			_ = candidateinvite.UpdateResultAndStatus(ctx, inviteID, workspaceID, map[string]interface{}{
				"error": map[string]interface{}{
					"stage":       "transcript_upload",
					"message":     err.Error(),
					"occurred_at": time.Now().UTC().Format(time.RFC3339),
				},
			}, candidateinvite.StatusFailed)
			httputil.RespondError(w, http.StatusInternalServerError, "Failed to persist transcript")
			return
		}

		if err := candidateinvite.UpdateTranscript(ctx, inviteID, workspaceID, transcriptKey); err != nil {
			log4v.WithError(err).WithField("invite", inviteCtx.InviteID).Warn("Failed to update invite transcript key")
		}
	}

	transcriptData := &evaluation.TranscriptData{ConversationText: transcriptText}
	if foundFromMongo {
		transcriptData.Problem = getMapFromMap(transcript, "problem")
		transcriptData.FinalCode = getStringFromMap(transcript, "final_code")
		transcriptData.CodeLanguage = getStringFromMap(transcript, "code_language")
	}

	cfg, err := testconfig.FindByWorkspaceID(ctx, workspaceID)
	if err != nil {
		log4v.WithError(err).WithField("workspace_id", inviteCtx.WorkspaceID).Error("Failed to fetch test config")
		httputil.RespondError(w, http.StatusInternalServerError, "Failed to fetch test config")
		return
	}

	criteria := buildEvaluationCriteria(test, cfg)
	if len(criteria) == 0 {
		log4v.WithField("test_id", inviteCtx.TestID).Error("No scoring criteria configured for test")
		httputil.RespondError(w, http.StatusBadRequest, "No scoring criteria configured for test")
		return
	}

	evaluator := evaluation.NewEvaluator()
	if !evaluator.IsAvailable() {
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
		log4v.WithError(evalErr).WithField("room", roomName).Error("Failed to evaluate transcript")
		_ = candidateinvite.UpdateResultAndStatus(ctx, inviteID, workspaceID, map[string]interface{}{
			"error": map[string]interface{}{
				"stage":       "evaluation",
				"message":     evalErr.Error(),
				"attempts":    3,
				"occurred_at": time.Now().UTC().Format(time.RFC3339),
			},
		}, candidateinvite.StatusFailed)
		httputil.RespondError(w, http.StatusInternalServerError, fmt.Sprintf("Failed to evaluate transcript: %v", evalErr))
		return
	}

	overallScore := computeOverallScore(result.Criteria)
	responseCriteria := mergeCriteriaWithScores(criteria, result.Criteria)
	storedResult := map[string]interface{}{
		"criteria":      responseCriteria,
		"summary":       result.Summary,
		"overall_score": overallScore,
	}

	if err := candidateinvite.UpdateResultAndStatus(ctx, inviteID, workspaceID, storedResult, candidateinvite.StatusFinished); err != nil {
		log4v.WithError(err).WithField("invite", inviteCtx.InviteID).Error("Failed to store evaluation result")
	} else {
		if _, err := collection.DeleteMany(ctx, bson.M{"room_name": roomName}); err != nil {
			log4v.WithError(err).WithField("room", roomName).Warn("Failed to delete transcript documents after evaluation")
		}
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

func persistTranscriptToS3(ctx context.Context, workspaceID string, inviteID string, roomName string, transcriptText string) (string, error) {
	ts := time.Now().UTC().Format("20060102T150405Z")
	key := fmt.Sprintf("workspaces/%s/invites/%s/transcripts/%s-%s.txt", workspaceID, inviteID, roomName, ts)

	dir := filepath.Join(os.TempDir(), "apad-portal", "transcripts", workspaceID, inviteID)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}

	localPath := filepath.Join(dir, fmt.Sprintf("%s-%s.txt", roomName, ts))
	if err := os.WriteFile(localPath, []byte(transcriptText), 0o600); err != nil {
		return "", err
	}

	f, err := os.Open(localPath)
	if err != nil {
		return "", err
	}
	defer f.Close()

	if err := s3.UploadFile(ctx, key, f, "text/plain; charset=utf-8"); err != nil {
		return "", err
	}

	_ = os.Remove(localPath)
	return fmt.Sprintf("s3://%s/%s", s3.GetBucketName(), key), nil
}

func getStringFromMap(m bson.M, key string) string {
	if val, ok := m[key]; ok {
		if str, ok := val.(string); ok {
			return str
		}
	}
	return ""
}

func getMapFromMap(m bson.M, key string) map[string]interface{} {
	if val, ok := m[key]; ok {
		if mapVal, ok := val.(map[string]interface{}); ok {
			return mapVal
		}
		if doc, ok := val.(bson.M); ok {
			result := make(map[string]interface{})
			for k, v := range doc {
				result[k] = v
			}
			return result
		}
	}
	return make(map[string]interface{})
}

func computeOverallScore(criteria []evaluation.CriterionScore) float64 {
	if len(criteria) == 0 {
		return 0
	}
	total := 0.0
	count := 0.0
	for _, c := range criteria {
		total += c.Score
		count++
	}
	if count == 0 {
		return 0
	}
	return total / count
}

func buildEvaluationCriteria(test *testtemplate.TestTemplate, cfg *testconfig.TestConfig) []evaluation.Criterion {
	if cfg == nil || len(cfg.ScoringCriteria) == 0 {
		return nil
	}

	selected := map[primitive.ObjectID]bool{}
	for _, id := range test.ScoringCriteriaIDs {
		selected[id] = true
	}

	criteria := make([]evaluation.Criterion, 0, len(cfg.ScoringCriteria))
	for _, option := range cfg.ScoringCriteria {
		if len(selected) == 0 || selected[option.ID] {
			criteria = append(criteria, evaluation.Criterion{
				ID:          option.ID.Hex(),
				Name:        option.Name,
				Description: option.Description,
			})
		}
	}

	return criteria
}

func mergeCriteriaWithScores(criteria []evaluation.Criterion, scores []evaluation.CriterionScore) []EvaluationCriterion {
	byID := make(map[string]evaluation.CriterionScore, len(scores))
	for _, score := range scores {
		byID[score.ID] = score
	}

	out := make([]EvaluationCriterion, 0, len(criteria))
	for _, c := range criteria {
		score, ok := byID[c.ID]
		if !ok {
			score = evaluation.CriterionScore{
				ID:     c.ID,
				Name:   c.Name,
				Score:  0,
				Reason: "No evaluation provided.",
			}
		}
		name := score.Name
		if strings.TrimSpace(name) == "" {
			name = c.Name
		}
		reason := score.Reason
		if strings.TrimSpace(reason) == "" {
			reason = "No reason provided."
		}
		out = append(out, EvaluationCriterion{
			ID:          c.ID,
			Name:        name,
			Description: c.Description,
			Score:       score.Score,
			Reason:      reason,
		})
	}
	return out
}

func tryBuildEvaluationResponse(result map[string]interface{}) (EvaluationResponse, bool) {
	var resp EvaluationResponse
	rawCriteria, ok := result["criteria"]
	if !ok {
		return resp, false
	}

	items, ok := rawCriteria.([]interface{})
	if !ok {
		return resp, false
	}
	resp.Criteria = make([]EvaluationCriterion, 0, len(items))
	for _, item := range items {
		m, ok := item.(map[string]interface{})
		if !ok {
			continue
		}
		resp.Criteria = append(resp.Criteria, EvaluationCriterion{
			ID:          toString(m["id"]),
			Name:        toString(m["name"]),
			Description: toString(m["description"]),
			Score:       toFloat64(m["score"]),
			Reason:      toString(m["reason"]),
		})
	}

	resp.Summary = toString(result["summary"])
	resp.OverallScore = toFloat64(result["overall_score"])
	return resp, true
}

func toString(v interface{}) string {
	switch x := v.(type) {
	case string:
		return x
	case fmt.Stringer:
		return x.String()
	default:
		return ""
	}
}

func toFloat64(v interface{}) float64 {
	switch x := v.(type) {
	case float64:
		return x
	case float32:
		return float64(x)
	case int:
		return float64(x)
	case int32:
		return float64(x)
	case int64:
		return float64(x)
	case json.Number:
		if f, err := x.Float64(); err == nil {
			return f
		}
	case string:
		if f, err := strconv.ParseFloat(strings.TrimSpace(x), 64); err == nil {
			return f
		}
	}
	return 0
}

func downloadTranscriptTextFromS3(ctx context.Context, uri string) (string, error) {
	trimmed := strings.TrimSpace(uri)
	if !strings.HasPrefix(trimmed, "s3://") {
		return "", fmt.Errorf("unsupported transcript uri: %s", uri)
	}
	rest := strings.TrimPrefix(trimmed, "s3://")
	parts := strings.SplitN(rest, "/", 2)
	if len(parts) != 2 {
		return "", fmt.Errorf("invalid transcript s3 uri: %s", uri)
	}
	key := parts[1]

	rc, err := s3.DownloadFile(ctx, key)
	if err != nil {
		return "", err
	}
	defer rc.Close()

	const maxBytes = 5 << 20 // 5MB
	b, err := io.ReadAll(io.LimitReader(rc, maxBytes+1))
	if err != nil {
		return "", err
	}
	if len(b) > maxBytes {
		return "", fmt.Errorf("transcript too large")
	}
	return string(b), nil
}

var dangerousKeywords = []string{
	"eval", "exec", "compile", "__import__",
	"os", "subprocess", "socket", "shutil",
	"pathlib", "sys", "ctypes", "pickle",
	"importlib", "multiprocessing", "threading",
	"open", "getattr", "setattr", "globals", "locals",
}

func containsDangerousKeyword(code string) (bool, string) {
	codeLower := strings.ToLower(code)
	for _, keyword := range dangerousKeywords {
		var pattern string
		if strings.HasPrefix(keyword, "__") && strings.HasSuffix(keyword, "__") {
			pattern = regexp.QuoteMeta(keyword)
		} else {
			pattern = fmt.Sprintf(`\b%s\b`, regexp.QuoteMeta(keyword))
		}
		matched, err := regexp.MatchString(pattern, codeLower)
		if err == nil && matched {
			return true, keyword
		}
	}
	return false, ""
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

	hasDangerous, keyword := containsDangerousKeyword(req.Code)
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
