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

	"github.com/gorilla/mux"
	"go.mongodb.org/mongo-driver/bson"
	mongodriver "go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"

	"github.com/apadlab/portal-backend/pkg/evaluation"
	httputil "github.com/apadlab/portal-backend/pkg/http"
	lksdkpkg "github.com/apadlab/portal-backend/pkg/livekit"
	"github.com/apadlab/portal-backend/pkg/log4v"
	"github.com/apadlab/portal-backend/pkg/mongo"
)

func DeleteRoom(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	_ = context.Background() // ensure context package is recognized as used
	vars := mux.Vars(r)
	roomName := vars["roomName"]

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

func GetTranscript(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	vars := mux.Vars(r)
	roomName := vars["roomName"]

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

func EvaluateTranscript(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	vars := mux.Vars(r)
	roomName := vars["roomName"]

	log4v.WithField("method", r.Method).WithField("path", r.URL.Path).WithField("roomName", roomName).Info("EvaluateTranscript called")

	if roomName == "" {
		httputil.RespondError(w, http.StatusBadRequest, "Missing room name")
		return
	}

	db := mongo.GetDatabase()
	collection := db.Collection("transcripts")

	var transcript bson.M
	maxAttempts := 20
	delay := 500 * time.Millisecond

	for attempt := 0; attempt < maxAttempts; attempt++ {
		err := collection.FindOne(
			ctx,
			bson.M{"room_name": roomName},
			options.FindOne().SetSort(bson.M{"saved_at": -1}),
		).Decode(&transcript)

		if err == nil {
			log4v.WithField("room", roomName).WithField("attempt", attempt+1).Info("Transcript found")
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
			log4v.WithField("room", roomName).Error("Transcript not found after all retry attempts")
			httputil.RespondError(w, http.StatusNotFound, "Transcript not found - it may not have been saved yet. Please try again in a moment.")
			return
		}
	}

	transcriptData := &evaluation.TranscriptData{
		ConversationText: getStringFromMap(transcript, "text_format"),
		Problem:          getMapFromMap(transcript, "problem"),
		FinalCode:        getStringFromMap(transcript, "final_code"),
		CodeLanguage:     getStringFromMap(transcript, "code_language"),
	}

	evaluator := evaluation.NewEvaluator()
	if !evaluator.IsAvailable() {
		httputil.RespondError(w, http.StatusServiceUnavailable, "Evaluation service not available (OpenAI not configured)")
		return
	}

	result, err := evaluator.Evaluate(ctx, transcriptData)
	if err != nil {
		log4v.WithError(err).WithField("room", roomName).Error("Failed to evaluate transcript")
		httputil.RespondError(w, http.StatusInternalServerError, fmt.Sprintf("Failed to evaluate transcript: %v", err))
		return
	}

	httputil.RespondJSON(w, http.StatusOK, EvaluationResponse{
		Metrics: EvaluationMetrics{
			ProblemUnderstanding:       result.Metrics.ProblemUnderstanding,
			CodeQuality:                result.Metrics.CodeQuality,
			Communication:              result.Metrics.Communication,
			ProblemSolving:             result.Metrics.ProblemSolving,
			TechnicalKnowledge:         result.Metrics.TechnicalKnowledge,
			ProblemUnderstandingReason: result.Metrics.ProblemUnderstandingReason,
			CodeQualityReason:          result.Metrics.CodeQualityReason,
			CommunicationReason:        result.Metrics.CommunicationReason,
			ProblemSolvingReason:       result.Metrics.ProblemSolvingReason,
			TechnicalKnowledgeReason:   result.Metrics.TechnicalKnowledgeReason,
		},
		Summary: result.Summary,
	})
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
