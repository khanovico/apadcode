package cmd

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/spf13/cobra"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	mongodriver "go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"

	dbmongo "github.com/apadlab/portal-backend/pkg/mongo"
)

type legacyChatTurn struct {
	Speaker      string
	Text         string
	TimestampUTC *time.Time
}

type legacyReasoningLog struct {
	LogID        string
	Reasoning    string
	Action       string
	TimestampUTC *time.Time
}

type unifiedReasoningLog struct {
	Reasoning string `bson:"reasoning" json:"reasoning"`
	Action    string `bson:"action" json:"action"`
}

type unifiedProblemLog struct {
	Speaker          string               `bson:"speaker" json:"speaker"`
	ReasoningLog     *unifiedReasoningLog `bson:"reasoning_log,omitempty" json:"reasoning_log,omitempty"`
	Text             string               `bson:"text" json:"text"`
	TimeFromBegining int                  `bson:"time_from_begining" json:"time_from_begining"`
	LogID            string               `bson:"log_id" json:"log_id"`
}

var (
	migrateCandidateInviteID          string
	migrateCandidateInviteWorkspaceID string
	migrateCandidateInviteAll         bool
	migrateCandidateInviteVerbose     bool
	migrateCandidateInviteApply       bool
)

type migrateInviteOutcome struct {
	InviteID          string
	WorkspaceID       string
	ProblemID         string
	Entries           int
	Skipped           bool
	SkipReason        string
	PersistMatched    int64
	PersistModified   int64
	PreviewProblemLog []unifiedProblemLog
}

type migrateBatchSummary struct {
	Total    int
	Migrated int
	Skipped  int
	Errors   int
	Matched  int64
	Modified int64
}

var migrateCandidateInviteHistoryCmd = &cobra.Command{
	Use:   "migrate-candidate-invite-history",
	Short: "Migrate candidate_invites to unified problem_logs and remove chatHistory",
	RunE: func(cmd *cobra.Command, args []string) error {
		inviteID := strings.TrimSpace(migrateCandidateInviteID)
		if migrateCandidateInviteAll && inviteID != "" {
			return errors.New("use either --invite-id or --all, not both")
		}
		if !migrateCandidateInviteAll && inviteID == "" {
			return errors.New("either --invite-id or --all is required")
		}

		var err error
		var workspaceOID primitive.ObjectID
		if strings.TrimSpace(migrateCandidateInviteWorkspaceID) != "" {
			workspaceOID, err = primitive.ObjectIDFromHex(strings.TrimSpace(migrateCandidateInviteWorkspaceID))
			if err != nil {
				return fmt.Errorf("invalid workspace id: %w", err)
			}
		}

		ctx := context.Background()
		if err := dbmongo.Init(); err != nil {
			return fmt.Errorf("init mongo: %w", err)
		}
		defer func() {
			_ = dbmongo.Close()
		}()

		coll := dbmongo.GetDatabase().Collection("candidate_invites")
		if migrateCandidateInviteAll {
			summary, err := migrateAllCandidateInvites(
				ctx,
				coll,
				workspaceOID,
				migrateCandidateInviteApply,
				migrateCandidateInviteVerbose,
			)
			if err != nil {
				return err
			}
			fmt.Printf(
				"batch_migration_summary total=%d migrated=%d skipped=%d errors=%d matched=%d modified=%d apply=%t\n",
				summary.Total,
				summary.Migrated,
				summary.Skipped,
				summary.Errors,
				summary.Matched,
				summary.Modified,
				migrateCandidateInviteApply,
			)
			if !migrateCandidateInviteApply {
				fmt.Println("dry-run complete (no database update). Use --apply to persist.")
			}
			return nil
		}

		inviteOID, err := primitive.ObjectIDFromHex(inviteID)
		if err != nil {
			return fmt.Errorf("invalid invite id: %w", err)
		}
		readFilter := bson.M{"_id": inviteOID}
		if !workspaceOID.IsZero() {
			readFilter["workspaceId"] = workspaceOID
		}

		var rawDoc bson.M
		if err := coll.FindOne(ctx, readFilter).Decode(&rawDoc); err != nil {
			if errors.Is(err, mongodriver.ErrNoDocuments) {
				return fmt.Errorf("candidate invite not found for filter: %v", readFilter)
			}
			return fmt.Errorf("find invite: %w", err)
		}

		outcome, err := migrateCandidateInviteDocument(
			ctx,
			coll,
			rawDoc,
			migrateCandidateInviteApply,
			true,
		)
		if err != nil {
			return err
		}
		printMigrateOutcome(outcome, migrateCandidateInviteApply, true)
		return nil
	},
}

func init() {
	migrateCandidateInviteHistoryCmd.Flags().StringVar(
		&migrateCandidateInviteID,
		"invite-id",
		"",
		"Candidate invite id (_id) to migrate",
	)
	migrateCandidateInviteHistoryCmd.Flags().StringVar(
		&migrateCandidateInviteWorkspaceID,
		"workspace-id",
		"",
		"Workspace id override for additional scoping",
	)
	migrateCandidateInviteHistoryCmd.Flags().BoolVar(
		&migrateCandidateInviteAll,
		"all",
		false,
		"Migrate all candidate invites (optionally scoped by --workspace-id)",
	)
	migrateCandidateInviteHistoryCmd.Flags().BoolVar(
		&migrateCandidateInviteVerbose,
		"verbose",
		false,
		"Print per-document details in batch mode",
	)
	migrateCandidateInviteHistoryCmd.Flags().BoolVar(
		&migrateCandidateInviteApply,
		"apply",
		false,
		"Persist migration to MongoDB (default is dry-run)",
	)
	rootCmd.AddCommand(migrateCandidateInviteHistoryCmd)
}

func migrateAllCandidateInvites(
	ctx context.Context,
	coll *mongodriver.Collection,
	workspaceOID primitive.ObjectID,
	apply bool,
	verbose bool,
) (migrateBatchSummary, error) {
	filter := bson.M{}
	if !workspaceOID.IsZero() {
		filter["workspaceId"] = workspaceOID
	}

	cursor, err := coll.Find(
		ctx,
		filter,
		options.Find().SetProjection(
			bson.M{
				"_id":            1,
				"workspaceId":    1,
				"interviewState": 1,
				"chatHistory":    1,
			},
		),
	)
	if err != nil {
		return migrateBatchSummary{}, fmt.Errorf("list candidate invites: %w", err)
	}
	defer cursor.Close(ctx)

	summary := migrateBatchSummary{}
	for cursor.Next(ctx) {
		summary.Total++

		var rawDoc bson.M
		if err := cursor.Decode(&rawDoc); err != nil {
			summary.Errors++
			fmt.Printf("migration_error decode_failed err=%v\n", err)
			continue
		}

		outcome, err := migrateCandidateInviteDocument(ctx, coll, rawDoc, apply, verbose)
		if err != nil {
			summary.Errors++
			fmt.Printf("migration_error invite=%s err=%v\n", resolveInviteID(rawDoc), err)
			continue
		}

		if outcome.Skipped {
			summary.Skipped++
		} else {
			summary.Migrated++
			summary.Matched += outcome.PersistMatched
			summary.Modified += outcome.PersistModified
		}
		if verbose {
			printMigrateOutcome(outcome, apply, false)
		}
	}
	if err := cursor.Err(); err != nil {
		return summary, fmt.Errorf("iterate candidate invites: %w", err)
	}

	return summary, nil
}

func migrateCandidateInviteDocument(
	ctx context.Context,
	coll *mongodriver.Collection,
	rawDoc bson.M,
	apply bool,
	includePreview bool,
) (migrateInviteOutcome, error) {
	inviteOID, ok := rawDoc["_id"].(primitive.ObjectID)
	if !ok || inviteOID.IsZero() {
		return migrateInviteOutcome{}, errors.New("candidate invite has missing/invalid _id")
	}

	resolvedWorkspaceOID, ok := rawDoc["workspaceId"].(primitive.ObjectID)
	if !ok || resolvedWorkspaceOID.IsZero() {
		return migrateInviteOutcome{}, fmt.Errorf(
			"candidate invite %s has missing/invalid workspaceId",
			inviteOID.Hex(),
		)
	}

	outcome := migrateInviteOutcome{
		InviteID:    inviteOID.Hex(),
		WorkspaceID: resolvedWorkspaceOID.Hex(),
	}

	interviewState, ok := toStringAnyMap(rawDoc["interviewState"])
	if !ok || len(interviewState) == 0 {
		outcome.Skipped = true
		outcome.SkipReason = "missing interviewState"
		return outcome, nil
	}

	logsByProblem, ok := toStringAnyMap(interviewState["logs"])
	if !ok || len(logsByProblem) == 0 {
		outcome.Skipped = true
		outcome.SkipReason = "missing interviewState.logs"
		return outcome, nil
	}

	activeProblemID := strings.TrimSpace(readString(interviewState["active_problem_id"]))
	if activeProblemID == "" {
		keys := make([]string, 0, len(logsByProblem))
		for key := range logsByProblem {
			key = strings.TrimSpace(key)
			if key != "" {
				keys = append(keys, key)
			}
		}
		sort.Strings(keys)
		if len(keys) == 0 {
			outcome.Skipped = true
			outcome.SkipReason = "no valid problem id in interviewState.logs"
			return outcome, nil
		}
		activeProblemID = keys[0]
	}
	outcome.ProblemID = activeProblemID

	activeProblemGroup, ok := toStringAnyMap(logsByProblem[activeProblemID])
	if !ok {
		outcome.Skipped = true
		outcome.SkipReason = "active problem log group missing"
		return outcome, nil
	}

	alreadyUnified := isUnifiedProblemLogs(activeProblemGroup["problem_logs"])
	hasChatHistory := hasField(rawDoc, "chatHistory")
	if alreadyUnified && !hasChatHistory {
		outcome.Skipped = true
		outcome.SkipReason = "already unified and chatHistory absent"
		return outcome, nil
	}

	unifiedLogs := make([]unifiedProblemLog, 0)
	if alreadyUnified {
		entries, ok := parseUnifiedProblemLogs(activeProblemGroup["problem_logs"])
		if !ok || len(entries) == 0 {
			return outcome, fmt.Errorf("invite %s failed to parse unified problem_logs", inviteOID.Hex())
		}
		unifiedLogs = entries
	} else {
		legacyReasoningLogs := parseLegacyReasoningLogs(activeProblemGroup["problem_logs"])
		legacyChatHistory := parseLegacyChatTurns(rawDoc["chatHistory"])
		unifiedLogs = mergeLegacyConversation(
			legacyChatHistory,
			legacyReasoningLogs,
			resolveReferenceStartTime(interviewState, legacyChatHistory, legacyReasoningLogs),
		)
		if len(unifiedLogs) == 0 {
			outcome.Skipped = true
			outcome.SkipReason = "no legacy logs to merge"
			return outcome, nil
		}
	}

	outcome.Entries = len(unifiedLogs)
	if includePreview {
		outcome.PreviewProblemLog = unifiedLogs
	}

	activeProblemGroup["problem_logs"] = unifiedLogs
	logsByProblem[activeProblemID] = activeProblemGroup
	interviewState["logs"] = logsByProblem

	if !apply {
		return outcome, nil
	}

	updateResult, err := coll.UpdateOne(
		ctx,
		bson.M{
			"_id":         inviteOID,
			"workspaceId": resolvedWorkspaceOID,
		},
		bson.M{
			"$set": bson.M{
				"interviewState": interviewState,
				"updatedAt":      time.Now().UTC(),
			},
			"$unset": bson.M{"chatHistory": ""},
		},
	)
	if err != nil {
		return outcome, fmt.Errorf("update invite %s: %w", inviteOID.Hex(), err)
	}
	if updateResult.MatchedCount == 0 {
		return outcome, fmt.Errorf("update matched no documents for invite %s", inviteOID.Hex())
	}

	outcome.PersistMatched = updateResult.MatchedCount
	outcome.PersistModified = updateResult.ModifiedCount
	return outcome, nil
}

func printMigrateOutcome(outcome migrateInviteOutcome, apply bool, single bool) {
	if outcome.Skipped {
		fmt.Printf(
			"invite=%s workspace=%s problem=%s skipped reason=%s\n",
			outcome.InviteID,
			outcome.WorkspaceID,
			outcome.ProblemID,
			outcome.SkipReason,
		)
		return
	}

	fmt.Printf(
		"invite=%s workspace=%s problem=%s migrated_entries=%d apply=%t matched=%d modified=%d\n",
		outcome.InviteID,
		outcome.WorkspaceID,
		outcome.ProblemID,
		outcome.Entries,
		apply,
		outcome.PersistMatched,
		outcome.PersistModified,
	)
	if !single {
		return
	}
	preview, err := json.MarshalIndent(outcome.PreviewProblemLog, "", "  ")
	if err != nil {
		fmt.Printf("preview_problem_logs_error=%v\n", err)
		return
	}
	fmt.Printf("preview_problem_logs=%s\n", string(preview))
	if !apply {
		fmt.Println("dry-run complete (no database update). Use --apply to persist.")
	}
}

func resolveInviteID(rawDoc bson.M) string {
	if oid, ok := rawDoc["_id"].(primitive.ObjectID); ok {
		return oid.Hex()
	}
	return "unknown"
}

func mergeLegacyConversation(
	chatTurns []legacyChatTurn,
	reasoningLogs []legacyReasoningLog,
	referenceStart *time.Time,
) []unifiedProblemLog {
	out := make([]unifiedProblemLog, 0, len(chatTurns)+len(reasoningLogs))
	reasoningIdx := 0
	lastSeconds := 0

	for _, turn := range chatTurns {
		speaker := normalizeSpeaker(turn.Speaker)
		timeFromBegin := deriveTimeFromBegining(turn.TimestampUTC, referenceStart, lastSeconds)
		logID := uuid.NewString()
		var reasoning *unifiedReasoningLog

		if speaker == "AGENT" && reasoningIdx < len(reasoningLogs) {
			log := reasoningLogs[reasoningIdx]
			reasoningIdx++
			if strings.TrimSpace(log.LogID) != "" {
				logID = strings.TrimSpace(log.LogID)
			}
			if strings.TrimSpace(log.Reasoning) != "" || strings.TrimSpace(log.Action) != "" {
				reasoning = &unifiedReasoningLog{
					Reasoning: strings.TrimSpace(log.Reasoning),
					Action:    strings.TrimSpace(log.Action),
				}
			}
		}

		out = append(out, unifiedProblemLog{
			Speaker:          speaker,
			ReasoningLog:     reasoning,
			Text:             strings.TrimSpace(turn.Text),
			TimeFromBegining: timeFromBegin,
			LogID:            logID,
		})
		lastSeconds = timeFromBegin
	}

	for ; reasoningIdx < len(reasoningLogs); reasoningIdx++ {
		log := reasoningLogs[reasoningIdx]
		logID := strings.TrimSpace(log.LogID)
		if logID == "" {
			logID = uuid.NewString()
		}
		timeFromBegin := deriveTimeFromBegining(log.TimestampUTC, referenceStart, lastSeconds+1)
		reasoning := &unifiedReasoningLog{
			Reasoning: strings.TrimSpace(log.Reasoning),
			Action:    strings.TrimSpace(log.Action),
		}
		out = append(out, unifiedProblemLog{
			Speaker:          "AGENT",
			ReasoningLog:     reasoning,
			Text:             "",
			TimeFromBegining: timeFromBegin,
			LogID:            logID,
		})
		lastSeconds = timeFromBegin
	}

	sort.SliceStable(out, func(i, j int) bool {
		if out[i].TimeFromBegining != out[j].TimeFromBegining {
			return out[i].TimeFromBegining < out[j].TimeFromBegining
		}
		return i < j
	})
	return out
}

func resolveReferenceStartTime(
	interviewState map[string]interface{},
	chatTurns []legacyChatTurn,
	reasoningLogs []legacyReasoningLog,
) *time.Time {
	if parsed := parseTimestamp(readString(interviewState["time_started_utc"])); parsed != nil {
		return parsed
	}
	for _, turn := range chatTurns {
		if turn.TimestampUTC != nil {
			return turn.TimestampUTC
		}
	}
	for _, log := range reasoningLogs {
		if log.TimestampUTC != nil {
			return log.TimestampUTC
		}
	}
	return nil
}

func deriveTimeFromBegining(ts *time.Time, start *time.Time, fallback int) int {
	if ts == nil || start == nil {
		if fallback < 0 {
			return 0
		}
		return fallback
	}
	seconds := int(ts.Sub(*start).Seconds())
	if seconds < 0 {
		return 0
	}
	return seconds
}

func parseLegacyChatTurns(raw interface{}) []legacyChatTurn {
	items, ok := toAnySlice(raw)
	if !ok || len(items) == 0 {
		return nil
	}

	out := make([]legacyChatTurn, 0, len(items))
	for _, item := range items {
		m, ok := toStringAnyMap(item)
		if !ok {
			continue
		}
		speaker := readString(m["speaker"])
		text := readString(m["text"])
		ts := parseTimestamp(readString(firstNonNil(m["timestamp_utc"], m["timestampUtc"])))
		if speaker == "" && text == "" && ts == nil {
			continue
		}
		out = append(out, legacyChatTurn{
			Speaker:      speaker,
			Text:         text,
			TimestampUTC: ts,
		})
	}

	sort.SliceStable(out, func(i, j int) bool {
		ti := out[i].TimestampUTC
		tj := out[j].TimestampUTC
		if ti != nil && tj != nil {
			if !ti.Equal(*tj) {
				return ti.Before(*tj)
			}
		} else if ti != nil {
			return true
		} else if tj != nil {
			return false
		}
		return i < j
	})
	return out
}

func parseLegacyReasoningLogs(raw interface{}) []legacyReasoningLog {
	items, ok := toAnySlice(raw)
	if !ok || len(items) == 0 {
		return nil
	}

	out := make([]legacyReasoningLog, 0, len(items))
	for _, item := range items {
		m, ok := toStringAnyMap(item)
		if !ok {
			continue
		}
		logID := readString(m["log_id"])
		reasoning := readString(m["reasoning"])
		action := readString(m["action"])
		ts := parseTimestamp(readString(firstNonNil(m["timestamp_utc"], m["timestampUtc"])))
		if logID == "" && reasoning == "" && action == "" && ts == nil {
			continue
		}
		out = append(out, legacyReasoningLog{
			LogID:        logID,
			Reasoning:    reasoning,
			Action:       action,
			TimestampUTC: ts,
		})
	}

	sort.SliceStable(out, func(i, j int) bool {
		ti := out[i].TimestampUTC
		tj := out[j].TimestampUTC
		if ti != nil && tj != nil {
			if !ti.Equal(*tj) {
				return ti.Before(*tj)
			}
		} else if ti != nil {
			return true
		} else if tj != nil {
			return false
		}
		return i < j
	})
	return out
}

func parseTimestamp(raw string) *time.Time {
	text := strings.TrimSpace(raw)
	if text == "" {
		return nil
	}
	formats := []string{
		time.RFC3339Nano,
		time.RFC3339,
	}
	for _, format := range formats {
		if t, err := time.Parse(format, text); err == nil {
			utc := t.UTC()
			return &utc
		}
	}
	return nil
}

func normalizeSpeaker(raw string) string {
	speaker := strings.ToUpper(strings.TrimSpace(raw))
	if speaker == "" {
		return "UNKNOWN"
	}
	return speaker
}

func toStringAnyMap(raw interface{}) (map[string]interface{}, bool) {
	switch value := raw.(type) {
	case map[string]interface{}:
		return value, true
	case primitive.M:
		return map[string]interface{}(value), true
	default:
		return nil, false
	}
}

func toAnySlice(raw interface{}) ([]interface{}, bool) {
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

func firstNonNil(values ...interface{}) interface{} {
	for _, value := range values {
		if value != nil {
			return value
		}
	}
	return nil
}

func hasField(doc map[string]interface{}, key string) bool {
	_, ok := doc[key]
	return ok
}

func isUnifiedProblemLogs(raw interface{}) bool {
	items, ok := toAnySlice(raw)
	if !ok || len(items) == 0 {
		return false
	}
	for _, item := range items {
		m, ok := toStringAnyMap(item)
		if !ok {
			continue
		}
		if m["speaker"] != nil && m["text"] != nil && m["time_from_begining"] != nil {
			return true
		}
	}
	return false
}

func parseUnifiedProblemLogs(raw interface{}) ([]unifiedProblemLog, bool) {
	items, ok := toAnySlice(raw)
	if !ok || len(items) == 0 {
		return nil, false
	}
	out := make([]unifiedProblemLog, 0, len(items))
	for _, item := range items {
		m, ok := toStringAnyMap(item)
		if !ok {
			continue
		}
		speaker := strings.TrimSpace(readString(m["speaker"]))
		text := strings.TrimSpace(readString(m["text"]))
		logID := strings.TrimSpace(readString(m["log_id"]))
		timeFromBegining, hasTime := toInt(m["time_from_begining"])
		if speaker == "" || !hasTime || logID == "" {
			continue
		}
		var reasoning *unifiedReasoningLog
		if rawReasoning, ok := toStringAnyMap(m["reasoning_log"]); ok {
			reasoning = &unifiedReasoningLog{
				Reasoning: strings.TrimSpace(readString(rawReasoning["reasoning"])),
				Action:    strings.TrimSpace(readString(rawReasoning["action"])),
			}
		}
		out = append(out, unifiedProblemLog{
			Speaker:          speaker,
			ReasoningLog:     reasoning,
			Text:             text,
			TimeFromBegining: timeFromBegining,
			LogID:            logID,
		})
	}
	return out, len(out) > 0
}

func toInt(raw interface{}) (int, bool) {
	switch v := raw.(type) {
	case int:
		return v, true
	case int32:
		return int(v), true
	case int64:
		return int(v), true
	case float64:
		return int(v), true
	default:
		return 0, false
	}
}
