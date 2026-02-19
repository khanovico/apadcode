package candidateinvite

import (
	"net/http"
	"sort"
	"strings"
	"time"

	"github.com/gorilla/mux"
	"go.mongodb.org/mongo-driver/bson/primitive"

	"github.com/apadlab/portal-backend/models/candidateinvite"
	"github.com/apadlab/portal-backend/models/testtemplate"
	"github.com/apadlab/portal-backend/pkg/contextx"
	httputil "github.com/apadlab/portal-backend/pkg/http"
	"github.com/apadlab/portal-backend/pkg/log4v"
	"github.com/apadlab/portal-backend/utils"
)

// GetCandidateInviteInterviewProcessHandler godoc
// @Summary Get candidate invite interview process details
// @Tags Candidate Invites
// @Produce json
// @Security BearerAuth
// @Param workspaceId path string true "Workspace ID"
// @Param testId path string true "Test ID"
// @Param inviteId path string true "Invite ID"
// @Success 200 {object} candidateInviteInterviewProcessResponse
// @Failure 400 {object} httputil.ErrorResponse
// @Failure 401 {object} httputil.ErrorResponse
// @Failure 404 {object} httputil.ErrorResponse
// @Failure 500 {object} httputil.ErrorResponse
// @Router /api/v1/workspaces/{workspaceId}/tests/{testId}/invites/{inviteId}/process [get]
func GetCandidateInviteInterviewProcessHandler(w http.ResponseWriter, r *http.Request) {
	authCtx, ok := contextx.GetAuth(r.Context())
	if !ok || authCtx.WorkspaceID.IsZero() {
		httputil.RespondError(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	vars := mux.Vars(r)
	testIDHex := vars["testId"]
	inviteIDHex := vars["inviteId"]

	testID, err := primitive.ObjectIDFromHex(testIDHex)
	if err != nil {
		httputil.RespondError(w, http.StatusBadRequest, "invalid test id")
		return
	}
	inviteID, err := primitive.ObjectIDFromHex(inviteIDHex)
	if err != nil {
		httputil.RespondError(w, http.StatusBadRequest, "invalid invite id")
		return
	}

	test, err := testtemplate.FindByID(r.Context(), testID, authCtx.WorkspaceID)
	if err != nil {
		log4v.WithError(err).Error("failed to get test for interview process")
		httputil.RespondError(w, http.StatusInternalServerError, "could not fetch test")
		return
	}
	if test == nil {
		httputil.RespondError(w, http.StatusNotFound, "test not found")
		return
	}

	invite, err := candidateinvite.FindByID(r.Context(), inviteID, authCtx.WorkspaceID)
	if err != nil {
		log4v.WithError(err).Error("failed to get invite for interview process")
		httputil.RespondError(w, http.StatusInternalServerError, "could not fetch invite")
		return
	}
	if invite == nil {
		httputil.RespondError(w, http.StatusNotFound, "invite not found")
		return
	}
	if invite.TestID != testID {
		httputil.RespondError(w, http.StatusBadRequest, "invite does not belong to this test")
		return
	}

	httputil.RespondJSON(w, http.StatusOK, buildCandidateInviteInterviewProcessResponse(invite))
}

func buildCandidateInviteInterviewProcessResponse(
	invite *candidateinvite.CandidateInvite,
) candidateInviteInterviewProcessResponse {
	return candidateInviteInterviewProcessResponse{
		ID:                  invite.ID,
		WorkspaceID:         invite.WorkspaceID,
		TestID:              invite.TestID,
		CandidateEmail:      invite.CandidateEmail,
		Status:              invite.Status,
		ProblemLogs:         extractProcessProblemLogs(invite.InterviewState),
		CriteriaEvaluations: extractCriteriaEvaluations(invite.InterviewState),
		ChatHistory:         extractChatHistory(invite.ChatHistory),
	}
}

func extractProcessProblemLogs(rawState map[string]interface{}) []candidateInviteProcessProblemLog {
	if len(rawState) == 0 {
		return []candidateInviteProcessProblemLog{}
	}
	rawLogs, ok := asStringAnyMap(rawState["logs"])
	if !ok || len(rawLogs) == 0 {
		return []candidateInviteProcessProblemLog{}
	}

	out := make([]candidateInviteProcessProblemLog, 0)
	for rawProblemID, groupRaw := range rawLogs {
		groupMap, ok := asStringAnyMap(groupRaw)
		if !ok {
			continue
		}
		entriesRaw, ok := asInterfaceList(groupMap["problem_logs"])
		if !ok || len(entriesRaw) == 0 {
			continue
		}
		problemID := strings.TrimSpace(rawProblemID)
		for _, entryRaw := range entriesRaw {
			entryMap, ok := asStringAnyMap(entryRaw)
			if !ok {
				continue
			}
			out = append(out, candidateInviteProcessProblemLog{
				ProblemID:    problemID,
				LogID:        readString(entryMap["log_id"]),
				TimestampUTC: readString(entryMap["timestamp_utc"]),
				Reasoning:    readString(entryMap["reasoning"]),
				Action:       readString(entryMap["action"]),
				ToolCalls:    extractProcessToolCalls(entryMap["tool_calls"]),
			})
		}
	}

	sort.SliceStable(out, func(i, j int) bool {
		ti, iHasTime := parseRFC3339Time(out[i].TimestampUTC)
		tj, jHasTime := parseRFC3339Time(out[j].TimestampUTC)
		if iHasTime && jHasTime {
			if !ti.Equal(tj) {
				return ti.Before(tj)
			}
		} else if iHasTime != jHasTime {
			return iHasTime
		}
		if out[i].LogID != out[j].LogID {
			return out[i].LogID < out[j].LogID
		}
		return out[i].ProblemID < out[j].ProblemID
	})

	return out
}

func extractProcessToolCalls(rawToolCalls interface{}) []candidateInviteProcessToolCall {
	items, ok := asInterfaceList(rawToolCalls)
	if !ok || len(items) == 0 {
		return nil
	}

	out := make([]candidateInviteProcessToolCall, 0, len(items))
	for _, item := range items {
		itemMap, ok := asStringAnyMap(item)
		if !ok {
			continue
		}
		name := readString(itemMap["name"])
		if name == "" {
			continue
		}
		args := map[string]interface{}{}
		if argsRaw, ok := asStringAnyMap(itemMap["arguments"]); ok {
			args = argsRaw
		}
		out = append(out, candidateInviteProcessToolCall{
			Name:      name,
			Arguments: args,
		})
	}
	return out
}

func extractCriteriaEvaluations(rawState map[string]interface{}) []candidateInviteCriteriaEvaluation {
	if len(rawState) == 0 {
		return []candidateInviteCriteriaEvaluation{}
	}
	rawEvaluations, ok := asStringAnyMap(rawState["global_criteria_evaluations"])
	if !ok || len(rawEvaluations) == 0 {
		return []candidateInviteCriteriaEvaluation{}
	}

	criteriaKeys := make([]string, 0, len(rawEvaluations))
	for key := range rawEvaluations {
		trimmed := strings.TrimSpace(key)
		if trimmed != "" {
			criteriaKeys = append(criteriaKeys, trimmed)
		}
	}
	sort.Strings(criteriaKeys)

	out := make([]candidateInviteCriteriaEvaluation, 0)
	for _, criterionKey := range criteriaKeys {
		entriesRaw, ok := asInterfaceList(rawEvaluations[criterionKey])
		if !ok || len(entriesRaw) == 0 {
			continue
		}
		for _, entryRaw := range entriesRaw {
			entryMap, ok := asStringAnyMap(entryRaw)
			if !ok {
				continue
			}
			score, ok := utils.ToFloat64OK(entryMap["score"])
			if !ok {
				continue
			}
			out = append(out, candidateInviteCriteriaEvaluation{
				CriterionKey: criterionKey,
				ReferenceLog: readString(entryMap["reference_log"]),
				Score:        score,
				Reason:       readString(entryMap["reason"]),
			})
		}
	}
	return out
}

func extractChatHistory(rawHistory []map[string]interface{}) []candidateInviteProcessChatTurn {
	if len(rawHistory) == 0 {
		return []candidateInviteProcessChatTurn{}
	}

	out := make([]candidateInviteProcessChatTurn, 0, len(rawHistory))
	for _, turn := range rawHistory {
		speaker := readString(turn["speaker"])
		text := readString(turn["text"])
		timestamp := readString(turn["timestamp_utc"])
		if speaker == "" && text == "" && timestamp == "" {
			continue
		}
		if speaker == "" {
			speaker = "unknown"
		}
		out = append(out, candidateInviteProcessChatTurn{
			Speaker:      speaker,
			Text:         text,
			TimestampUTC: timestamp,
		})
	}
	return out
}

func asStringAnyMap(raw interface{}) (map[string]interface{}, bool) {
	switch value := raw.(type) {
	case map[string]interface{}:
		return value, true
	case primitive.M:
		return map[string]interface{}(value), true
	default:
		return nil, false
	}
}

func asInterfaceList(raw interface{}) ([]interface{}, bool) {
	switch value := raw.(type) {
	case []interface{}:
		return value, true
	case primitive.A:
		return []interface{}(value), true
	default:
		return nil, false
	}
}

func readString(raw interface{}) string {
	text, ok := raw.(string)
	if !ok {
		return ""
	}
	return strings.TrimSpace(text)
}

func parseRFC3339Time(raw string) (time.Time, bool) {
	text := strings.TrimSpace(raw)
	if text == "" {
		return time.Time{}, false
	}
	t, err := time.Parse(time.RFC3339Nano, text)
	if err != nil {
		return time.Time{}, false
	}
	return t, true
}
