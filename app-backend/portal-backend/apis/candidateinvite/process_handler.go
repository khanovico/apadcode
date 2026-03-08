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
	problemLogs := extractProcessProblemLogs(invite.InterviewState)
	chatHistory := extractChatHistory(invite.ChatHistory)
	if len(chatHistory) == 0 {
		chatHistory = deriveChatHistoryFromProblemLogs(problemLogs, invite.InterviewState)
	}

	return candidateInviteInterviewProcessResponse{
		ID:                  invite.ID,
		WorkspaceID:         invite.WorkspaceID,
		TestID:              invite.TestID,
		CandidateEmail:      invite.CandidateEmail,
		Status:              invite.Status,
		ProblemLogs:         problemLogs,
		CriteriaEvaluations: extractCriteriaEvaluations(invite.InterviewState),
		ChatHistory:         chatHistory,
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
	startTime, hasStartTime := parseRFC3339Time(readString(rawState["time_started_utc"]))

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
			logItem := candidateInviteProcessProblemLog{
				ProblemID: problemID,
				LogID:     readString(entryMap["log_id"]),
				ToolCalls: extractProcessToolCalls(entryMap["tool_calls"]),
			}

			if speaker := strings.ToUpper(readString(entryMap["speaker"])); speaker != "" {
				logItem.Speaker = speaker
				logItem.Text = readString(entryMap["text"])
				if seconds, ok := readInt(entryMap["time_from_begining"]); ok {
					logItem.TimeFromBegining = max(0, seconds)
					if hasStartTime {
						logItem.TimestampUTC = startTime.Add(time.Duration(logItem.TimeFromBegining) * time.Second).UTC().Format(time.RFC3339Nano)
					}
				}
				if reasoningRaw, ok := asStringAnyMap(entryMap["reasoning_log"]); ok {
					reasoning := readString(reasoningRaw["reasoning"])
					action := readString(reasoningRaw["action"])
					if reasoning != "" || action != "" {
						logItem.ReasoningLog = &candidateInviteProcessReasoningLog{
							Reasoning: reasoning,
							Action:    action,
						}
						logItem.Reasoning = reasoning
						logItem.Action = action
					}
				}
				out = append(out, logItem)
				continue
			}

			logItem.Speaker = "AGENT"
			logItem.TimestampUTC = readString(entryMap["timestamp_utc"])
			logItem.Reasoning = readString(entryMap["reasoning"])
			logItem.Action = readString(entryMap["action"])
			if logItem.Reasoning != "" || logItem.Action != "" {
				logItem.ReasoningLog = &candidateInviteProcessReasoningLog{
					Reasoning: logItem.Reasoning,
					Action:    logItem.Action,
				}
			}
			if t, ok := parseRFC3339Time(logItem.TimestampUTC); ok && hasStartTime {
				logItem.TimeFromBegining = max(0, int(t.Sub(startTime).Seconds()))
			}
			out = append(out, logItem)
		}
	}

	sort.SliceStable(out, func(i, j int) bool {
		if out[i].TimeFromBegining != out[j].TimeFromBegining {
			return out[i].TimeFromBegining < out[j].TimeFromBegining
		}
		ti, iHasTimestamp := parseRFC3339Time(out[i].TimestampUTC)
		tj, jHasTimestamp := parseRFC3339Time(out[j].TimestampUTC)
		if iHasTimestamp && jHasTimestamp {
			if !ti.Equal(tj) {
				return ti.Before(tj)
			}
		} else if iHasTimestamp != jHasTimestamp {
			return iHasTimestamp
		}
		return false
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

func deriveChatHistoryFromProblemLogs(
	problemLogs []candidateInviteProcessProblemLog,
	rawState map[string]interface{},
) []candidateInviteProcessChatTurn {
	if len(problemLogs) == 0 {
		return []candidateInviteProcessChatTurn{}
	}
	startTime, hasStartTime := parseRFC3339Time(readString(rawState["time_started_utc"]))

	out := make([]candidateInviteProcessChatTurn, 0, len(problemLogs))
	for _, log := range problemLogs {
		if strings.TrimSpace(log.Speaker) == "" || strings.TrimSpace(log.Text) == "" {
			continue
		}
		timestamp := strings.TrimSpace(log.TimestampUTC)
		if timestamp == "" && hasStartTime {
			timestamp = startTime.Add(time.Duration(max(0, log.TimeFromBegining)) * time.Second).UTC().Format(time.RFC3339Nano)
		}
		out = append(out, candidateInviteProcessChatTurn{
			Speaker:      strings.TrimSpace(log.Speaker),
			Text:         strings.TrimSpace(log.Text),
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

func readInt(raw interface{}) (int, bool) {
	switch value := raw.(type) {
	case int:
		return value, true
	case int32:
		return int(value), true
	case int64:
		return int(value), true
	case float32:
		return int(value), true
	case float64:
		return int(value), true
	default:
		return 0, false
	}
}
