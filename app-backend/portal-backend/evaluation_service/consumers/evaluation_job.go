package consumers

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"strings"
	"time"

	amqp "github.com/rabbitmq/amqp091-go"
	"go.mongodb.org/mongo-driver/bson/primitive"

	"github.com/apadlab/portal-backend/evaluation_service/evaluation"
	"github.com/apadlab/portal-backend/models/candidateinvite"
	"github.com/apadlab/portal-backend/models/queues"
	"github.com/apadlab/portal-backend/models/testconfig"
	"github.com/apadlab/portal-backend/models/testtemplate"
	"github.com/apadlab/portal-backend/pkg/log4v"
	"github.com/apadlab/portal-backend/pkg/rmq"
	"github.com/apadlab/portal-backend/utils"
)

type NoReplyMailer interface {
	Send(to []string, subject, body string) error
}

type EvaluationConsumer struct {
	mailer NoReplyMailer
}

func NewEvaluationConsumer(mailer NoReplyMailer) *EvaluationConsumer {
	return &EvaluationConsumer{mailer: mailer}
}

func (c *EvaluationConsumer) Name() string {
	return "portal-candidate-evaluation"
}

func (c *EvaluationConsumer) Queue() string {
	return queues.EvaluationQueue
}

func (c *EvaluationConsumer) EnsureQueue() error {
	ch, err := rmq.GetChannel()
	if err != nil {
		return err
	}
	defer rmq.CloseChannel(ch)

	_, err = rmq.DeclareQueue(ch, queues.EvaluationQueue, true, false, false, false, nil)
	return err
}

// Handle consumes one evaluation queue message and executes the end-to-end
// evaluation flow for a single candidate invite.
//
// Lifecycle summary:
// 1. Parse/validate queue payload (invite/workspace identity).
// 2. Load invite in workspace scope and acquire evaluation lock.
// 3. Resolve criteria from test template + workspace config.
// 4. Prefer interview-state criterion-history evaluation.
// 5. Fall back to transcript-based evaluation when needed.
// 6. Persist final result and optionally send candidate email.
//
// Failure handling strategy:
//   - Invalid payload/data-shape issues are logged and dropped (non-retryable).
//   - Business/input failures are persisted to invite result error payload and the
//     invite is marked failed to prevent repeated poison-job retries.
//   - Unexpected repository/runtime errors are returned for upstream handling.
//
// Workspace isolation:
//   - The function never performs unscoped data access; every read/update uses
//     workspace-scoped repository methods and validated workspace IDs.
func (c *EvaluationConsumer) Handle(ctx context.Context, msg amqp.Delivery) error {
	var job queues.EvaluationJob
	if err := json.Unmarshal(msg.Body, &job); err != nil {
		log4v.WithError(err).WithField("body", string(msg.Body)).Warn("invalid evaluation job payload")
		return nil
	}

	if job.InviteID == "" || job.WorkspaceID == "" {
		log4v.WithField("inviteId", job.InviteID).WithField("workspaceId", job.WorkspaceID).Warn("evaluation job missing IDs")
		return nil
	}

	inviteID, err := primitive.ObjectIDFromHex(job.InviteID)
	if err != nil {
		log4v.WithError(err).WithField("inviteId", job.InviteID).Warn("invalid inviteId in payload")
		return nil
	}

	workspaceID, err := primitive.ObjectIDFromHex(job.WorkspaceID)
	if err != nil {
		log4v.WithError(err).WithField("workspaceId", job.WorkspaceID).Warn("invalid workspaceId in payload")
		return nil
	}

	inv, err := candidateinvite.FindByID(ctx, inviteID, workspaceID)
	if err != nil {
		return err
	}
	if inv == nil {
		log4v.WithField("inviteId", job.InviteID).WithField("workspaceId", job.WorkspaceID).Warn("invite not found for evaluation")
		return nil
	}

	if inv.Status == candidateinvite.StatusFinished && inv.Result != nil {
		return nil
	}
	if inv.Status == candidateinvite.StatusFailed || inv.EvaluationStatus == candidateinvite.EvaluationStatusFailed {
		return nil
	}

	roomName := strings.TrimSpace(inv.RoomName)
	if roomName == "" {
		roomName = strings.TrimSpace(job.RoomName)
	}

	acquired, err := candidateinvite.TryStartEvaluation(ctx, inviteID, workspaceID, roomName)
	if err != nil {
		return err
	}
	if !acquired {
		return nil
	}

	test, cfg, err := loadTestAndConfig(ctx, inv.TestID, workspaceID)
	if err != nil {
		log4v.WithError(err).WithField("test_id", inv.TestID.Hex()).Error("Failed to fetch test/config for evaluation")
		_ = candidateinvite.UpdateResultStatusAndEvaluation(ctx, inviteID, workspaceID, map[string]interface{}{
			"error": map[string]interface{}{
				"stage":       "test_config",
				"message":     err.Error(),
				"occurred_at": time.Now().UTC().Format(time.RFC3339),
			},
		}, candidateinvite.StatusFailed, candidateinvite.EvaluationStatusFailed)
		return nil
	}

	criteria := evaluation.BuildEvaluationCriteria(test, cfg)
	if len(criteria) == 0 {
		_ = candidateinvite.UpdateResultStatusAndEvaluation(ctx, inviteID, workspaceID, map[string]interface{}{
			"error": map[string]interface{}{
				"stage":       "criteria",
				"message":     "No scoring criteria configured for test",
				"occurred_at": time.Now().UTC().Format(time.RFC3339),
			},
		}, candidateinvite.StatusFailed, candidateinvite.EvaluationStatusFailed)
		return nil
	}

	evaluator := evaluation.NewEvaluator()
	if criterionHistory, ok := buildCriterionHistoryFromInterviewState(inv.InterviewState, criteria); ok {
		if evaluator.IsAvailable() {
			stateLLMResult, stateEvalErr := evaluator.EvaluateFromCriterionHistory(ctx, criterionHistory, criteria)
			if stateEvalErr == nil {
				c.persistSuccessfulEvaluation(
					ctx,
					inviteID,
					workspaceID,
					inv,
					test,
					criteria,
					stateLLMResult,
					job.InviteID,
				)
				return nil
			}
			log4v.WithError(stateEvalErr).
				WithField("invite", job.InviteID).
				Warn("State-history LLM evaluation failed; falling back to deterministic aggregation")
		}
		if stateResult, ok := evaluateFromInterviewState(inv.InterviewState, criteria); ok {
			c.persistSuccessfulEvaluation(
				ctx,
				inviteID,
				workspaceID,
				inv,
				test,
				criteria,
				stateResult,
				job.InviteID,
			)
			return nil
		}
	}

	if inv.Transcript == "" {
		_ = candidateinvite.UpdateResultStatusAndEvaluation(ctx, inviteID, workspaceID, map[string]interface{}{
			"error": map[string]interface{}{
				"stage":       "evaluation_input_missing",
				"message":     "No interviewState evaluations or transcript available for evaluation",
				"occurred_at": time.Now().UTC().Format(time.RFC3339),
			},
		}, candidateinvite.StatusFailed, candidateinvite.EvaluationStatusFailed)
		return nil
	}

	transcriptURI := inv.Transcript

	_, key, err := utils.ParseS3URI(transcriptURI)
	if err != nil {
		_ = candidateinvite.UpdateResultStatusAndEvaluation(ctx, inviteID, workspaceID, map[string]interface{}{
			"error": map[string]interface{}{
				"stage":       "transcript_pointer",
				"message":     err.Error(),
				"occurred_at": time.Now().UTC().Format(time.RFC3339),
			},
		}, candidateinvite.StatusFailed, candidateinvite.EvaluationStatusFailed)
		return nil
	}

	raw, err := utils.DownloadS3Object(ctx, key, 10<<20)
	if err != nil {
		_ = candidateinvite.UpdateResultStatusAndEvaluation(ctx, inviteID, workspaceID, map[string]interface{}{
			"error": map[string]interface{}{
				"stage":       "transcript_download",
				"message":     err.Error(),
				"occurred_at": time.Now().UTC().Format(time.RFC3339),
			},
		}, candidateinvite.StatusFailed, candidateinvite.EvaluationStatusFailed)
		return nil
	}

	transcriptData, err := parseTranscript(raw)
	if err != nil {
		_ = candidateinvite.UpdateResultStatusAndEvaluation(ctx, inviteID, workspaceID, map[string]interface{}{
			"error": map[string]interface{}{
				"stage":       "transcript_parse",
				"message":     err.Error(),
				"occurred_at": time.Now().UTC().Format(time.RFC3339),
			},
		}, candidateinvite.StatusFailed, candidateinvite.EvaluationStatusFailed)
		return nil
	}

	if !evaluator.IsAvailable() {
		_ = candidateinvite.UpdateResultStatusAndEvaluation(ctx, inviteID, workspaceID, map[string]interface{}{
			"error": map[string]interface{}{
				"stage":       "evaluation",
				"message":     "Evaluation service not available (OpenAI not configured)",
				"occurred_at": time.Now().UTC().Format(time.RFC3339),
			},
		}, candidateinvite.StatusFailed, candidateinvite.EvaluationStatusFailed)
		return nil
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
		_ = candidateinvite.UpdateResultStatusAndEvaluation(ctx, inviteID, workspaceID, map[string]interface{}{
			"error": map[string]interface{}{
				"stage":       "evaluation",
				"message":     evalErr.Error(),
				"attempts":    3,
				"occurred_at": time.Now().UTC().Format(time.RFC3339),
			},
		}, candidateinvite.StatusFailed, candidateinvite.EvaluationStatusFailed)
		return nil
	}

	c.persistSuccessfulEvaluation(
		ctx,
		inviteID,
		workspaceID,
		inv,
		test,
		criteria,
		result,
		job.InviteID,
	)

	return nil
}

type storedCriterion struct {
	ID          string  `bson:"id" json:"id"`
	Name        string  `bson:"name" json:"name"`
	Description string  `bson:"description,omitempty" json:"description,omitempty"`
	Score       float64 `bson:"score" json:"score"`
	Reason      string  `bson:"reason" json:"reason"`
}

type interviewStateCriterionEntry struct {
	RawScore     float64
	Reason       string
	ReferenceLog string
}

type interviewStateScoreScale int

const (
	interviewStateScale0to1 interviewStateScoreScale = iota + 1
	interviewStateScale0to5
	interviewStateScale0to10
)

// evaluateFromInterviewState builds final criterion scores from AgentV2's
// per-turn rubric signals stored in `candidate_invites.interviewState`.
//
// Aggregation behavior:
//   - Uses `global_criteria_evaluations` as canonical per-criterion history.
//   - Applies recency-weighted averaging so later turns influence the final
//     score more than early exploratory turns.
//   - Normalizes source scales to the portal's 0..5 score range.
//   - Preserves deterministic output by aligning to configured test criteria.
//
// Return contract:
//   - `ok=false` means this path could not produce a reliable result and caller
//     should continue with fallback evaluation logic.
//   - `ok=true` always returns one score entry per configured criterion so
//     storage/UI layers can rely on stable shape.
func evaluateFromInterviewState(
	rawState map[string]interface{},
	criteria []evaluation.Criterion,
) (*evaluation.EvaluationResult, bool) {
	if len(rawState) == 0 || len(criteria) == 0 {
		return nil, false
	}
	rawEvaluations, ok := asStringAnyMap(rawState["global_criteria_evaluations"])
	if !ok || len(rawEvaluations) == 0 {
		return nil, false
	}

	evaluationsByCriterion, scale, totalSignals, ok := collectInterviewStateEntries(rawEvaluations)
	if !ok || len(evaluationsByCriterion) == 0 {
		return nil, false
	}
	out := make([]evaluation.CriterionScore, 0, len(criteria))
	missing := make([]string, 0)
	evaluatedCriteria := 0

	for _, criterion := range criteria {
		key := normalizeCriterionKey(criterion.Name)
		entries := evaluationsByCriterion[key]
		if len(entries) == 0 {
			missing = append(missing, criterion.Name)
			out = append(out, evaluation.CriterionScore{
				ID:     criterion.ID,
				Name:   criterion.Name,
				Score:  1.0,
				Reason: "No evaluated interview evidence was captured for this criterion; assigned baseline 1.0/5.0.",
			})
			continue
		}
		aggregatedScore, reason := aggregateInterviewStateCriterion(entries, scale)
		out = append(out, evaluation.CriterionScore{
			ID:     criterion.ID,
			Name:   criterion.Name,
			Score:  aggregatedScore,
			Reason: reason,
		})
		evaluatedCriteria++
	}

	summary := buildInterviewStateSummary(
		evaluatedCriteria,
		len(criteria),
		totalSignals,
	)
	return &evaluation.EvaluationResult{
		Criteria:             out,
		Summary:              summary,
		MissingCriteriaNames: missing,
	}, true
}

// aggregateInterviewStateCriterion folds multiple turn-level signals for a
// single criterion into one final score and reason.
//
// Design rationale:
//   - Uses recency weights (1..N) so later, refined evidence has stronger impact
//     than early exploratory turns.
//   - Normalizes scores to 0..5 and rounds to one decimal for deterministic and
//     UI-friendly persistence.
//   - Chooses the latest non-empty reason as the base explanation and annotates
//     it when multiple turns were aggregated.
func aggregateInterviewStateCriterion(
	entries []interviewStateCriterionEntry,
	scale interviewStateScoreScale,
) (float64, string) {
	if len(entries) == 0 {
		return 0, "No evaluation provided."
	}
	weightedSum := 0.0
	weightTotal := 0.0
	latestReason := "No reason provided."

	for idx, entry := range entries {
		normalizedScore := normalizeInterviewStateScore(entry.RawScore, scale)
		weight := float64(idx + 1)
		weightedSum += normalizedScore * weight
		weightTotal += weight
		if strings.TrimSpace(entry.Reason) != "" {
			latestReason = entry.Reason
		}
	}

	finalScore := 0.0
	if weightTotal > 0 {
		finalScore = weightedSum / weightTotal
	}
	finalScore = math.Round(utils.ClampFloat64(finalScore, 0, 5)*10) / 10

	if len(entries) == 1 {
		return finalScore, latestReason
	}
	return finalScore, fmt.Sprintf(
		"%s (aggregated from %d evaluated turns)",
		latestReason,
		len(entries),
	)
}

// buildCriterionHistoryFromInterviewState transforms raw interview-state
// criterion evaluations into strongly typed history for LLM synthesis.
//
// Responsibilities:
//   - Preserve configured criterion ordering/identity so evaluator output can be
//     mapped back deterministically.
//   - Attach both raw and normalized scores for transparency and robust scoring.
//   - Carry per-turn reason/reference metadata as evidence context.
//
// `ok=false` indicates insufficient usable signals, allowing caller to proceed
// to deterministic or transcript fallback paths.
func buildCriterionHistoryFromInterviewState(
	rawState map[string]interface{},
	criteria []evaluation.Criterion,
) ([]evaluation.CriterionHistory, bool) {
	if len(rawState) == 0 || len(criteria) == 0 {
		return nil, false
	}
	rawEvaluations, ok := asStringAnyMap(rawState["global_criteria_evaluations"])
	if !ok || len(rawEvaluations) == 0 {
		return nil, false
	}

	evaluationsByCriterion, scale, _, ok := collectInterviewStateEntries(rawEvaluations)
	if !ok || len(evaluationsByCriterion) == 0 {
		return nil, false
	}

	history := make([]evaluation.CriterionHistory, 0, len(criteria))
	hasAnyEntries := false
	for _, criterion := range criteria {
		entries := evaluationsByCriterion[normalizeCriterionKey(criterion.Name)]
		historyEntries := make([]evaluation.CriterionHistoryEntry, 0, len(entries))
		for _, entry := range entries {
			historyEntries = append(historyEntries, evaluation.CriterionHistoryEntry{
				RawScore:            entry.RawScore,
				NormalizedScore0To5: normalizeInterviewStateScore(entry.RawScore, scale),
				Reason:              entry.Reason,
				ReferenceLog:        entry.ReferenceLog,
			})
		}
		if len(historyEntries) > 0 {
			hasAnyEntries = true
		}
		history = append(history, evaluation.CriterionHistory{
			ID:          criterion.ID,
			Name:        criterion.Name,
			Description: criterion.Description,
			Entries:     historyEntries,
		})
	}
	if !hasAnyEntries {
		return nil, false
	}
	return history, true
}

// collectInterviewStateEntries parses `global_criteria_evaluations` from a
// loose Mongo payload into typed grouped entries.
//
// Key behaviors:
// - Accepts both native map/slice and BSON-decoded `primitive.M`/`primitive.A`.
// - Skips malformed items while preserving valid signals (best-effort parse).
// - Tracks max raw score to infer original scoring scale for normalization.
//
// Output values:
// - grouped criterion entries by normalized criterion key
// - detected score scale
// - total count of valid evidence signals
// - `ok=false` if no valid criterion evidence exists
func collectInterviewStateEntries(
	rawEvaluations map[string]interface{},
) (map[string][]interviewStateCriterionEntry, interviewStateScoreScale, int, bool) {
	evaluationsByCriterion := make(map[string][]interviewStateCriterionEntry, len(rawEvaluations))
	maxRawScore := 0.0
	totalSignals := 0

	for rawCriterion, rawEntries := range rawEvaluations {
		criterionKey := normalizeCriterionKey(rawCriterion)
		if criterionKey == "" {
			continue
		}
		entryItems, ok := asInterfaceList(rawEntries)
		if !ok || len(entryItems) == 0 {
			continue
		}
		for _, item := range entryItems {
			entryMap, ok := asStringAnyMap(item)
			if !ok {
				continue
			}
			score, ok := utils.ToFloat64OK(entryMap["score"])
			if !ok {
				continue
			}
			if score > maxRawScore {
				maxRawScore = score
			}
			reason, _ := entryMap["reason"].(string)
			referenceLog, _ := entryMap["reference_log"].(string)
			evaluationsByCriterion[criterionKey] = append(
				evaluationsByCriterion[criterionKey],
				interviewStateCriterionEntry{
					RawScore:     score,
					Reason:       strings.TrimSpace(reason),
					ReferenceLog: strings.TrimSpace(referenceLog),
				},
			)
			totalSignals++
		}
	}

	if len(evaluationsByCriterion) == 0 || totalSignals == 0 {
		return nil, interviewStateScale0to5, 0, false
	}
	return evaluationsByCriterion, detectInterviewStateScoreScale(maxRawScore), totalSignals, true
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

func buildInterviewStateSummary(
	evaluatedCriteria int,
	totalCriteria int,
	totalSignals int,
) string {
	if totalCriteria <= 0 {
		return "No scoring criteria were configured."
	}
	if evaluatedCriteria <= 0 {
		return "No criterion evaluations were captured in interview state."
	}
	return fmt.Sprintf(
		"Evaluation aggregated from interview-state rubric signals: %d/%d criteria evaluated across %d evidence turns.",
		evaluatedCriteria,
		totalCriteria,
		totalSignals,
	)
}

func normalizeCriterionKey(name string) string {
	trimmed := strings.TrimSpace(name)
	if trimmed == "" {
		return ""
	}
	fields := strings.Fields(trimmed)
	return strings.ToLower(strings.Join(fields, " "))
}

func detectInterviewStateScoreScale(maxRawScore float64) interviewStateScoreScale {
	if maxRawScore <= 1 {
		return interviewStateScale0to1
	}
	if maxRawScore <= 5 {
		return interviewStateScale0to5
	}
	return interviewStateScale0to10
}

func normalizeInterviewStateScore(raw float64, scale interviewStateScoreScale) float64 {
	switch scale {
	case interviewStateScale0to1:
		return utils.ClampFloat64(raw*5, 0, 5)
	case interviewStateScale0to10:
		return utils.ClampFloat64((raw/10)*5, 0, 5)
	default:
		return utils.ClampFloat64(raw, 0, 5)
	}
}

// mergeCriteriaWithScores enforces a stable persistence shape by aligning model
// scores to configured criteria list.
//
// This guard prevents downstream API/UI/email breakage when evaluator output is
// sparse, reordered, or partially missing by always emitting one entry for each
// configured criterion with safe defaults.
func mergeCriteriaWithScores(criteria []evaluation.Criterion, scores []evaluation.CriterionScore) []storedCriterion {
	byID := make(map[string]evaluation.CriterionScore, len(scores))
	for _, score := range scores {
		byID[score.ID] = score
	}

	out := make([]storedCriterion, 0, len(criteria))
	for _, c := range criteria {
		score, ok := byID[c.ID]
		if !ok {
			score = evaluation.CriterionScore{
				ID:     c.ID,
				Name:   c.Name,
				Score:  1.0,
				Reason: "No evaluated interview evidence was captured for this criterion; assigned baseline 1.0/5.0.",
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
		out = append(out, storedCriterion{
			ID:          c.ID,
			Name:        name,
			Description: c.Description,
			Score:       score.Score,
			Reason:      reason,
		})
	}
	return out
}

// loadTestAndConfig fetches evaluation prerequisites in workspace scope.
//
// It exists to centralize repository access and error semantics used by the
// consumer's main flow:
// - Resolve the referenced test template.
// - Resolve workspace test configuration used to build scoring criteria.
// - Return explicit "test not found" when ID is valid but record is missing.
func loadTestAndConfig(ctx context.Context, testID, workspaceID primitive.ObjectID) (*testtemplate.TestTemplate, *testconfig.TestConfig, error) {
	test, err := testtemplate.FindByID(ctx, testID, workspaceID)
	if err != nil {
		return nil, nil, err
	}
	if test == nil {
		return nil, nil, fmt.Errorf("test not found")
	}
	cfg, err := testconfig.FindByWorkspaceID(ctx, workspaceID)
	if err != nil {
		return nil, nil, err
	}
	return test, cfg, nil
}

// persistSuccessfulEvaluation finalizes invite result state and optional
// candidate notification after evaluation succeeds.
//
// Responsibilities:
// - Compute overall score from criterion scores.
// - Normalize criterion result payload shape to configured criteria.
// - Persist final result and status transition (`finished` + `succeeded`).
// - Send result email when enabled by test/invite policy.
//
// Non-fatal behavior:
//   - Persistence/email failures are logged as warnings and do not bubble up as
//     hard errors because evaluation inference is already complete at this stage.
func (c *EvaluationConsumer) persistSuccessfulEvaluation(
	ctx context.Context,
	inviteID primitive.ObjectID,
	workspaceID primitive.ObjectID,
	inv *candidateinvite.CandidateInvite,
	test *testtemplate.TestTemplate,
	configuredCriteria []evaluation.Criterion,
	result *evaluation.EvaluationResult,
	inviteIDText string,
) {
	overallScore := evaluation.ComputeOverallScore(result.Criteria)
	responseCriteria := mergeCriteriaWithScores(configuredCriteria, result.Criteria)
	storedResult := map[string]interface{}{
		"criteria":      responseCriteria,
		"summary":       result.Summary,
		"overall_score": overallScore,
	}

	if err := candidateinvite.UpdateResultStatusAndEvaluation(ctx, inviteID, workspaceID, storedResult, candidateinvite.StatusFinished, candidateinvite.EvaluationStatusSucceeded); err != nil {
		log4v.WithError(err).WithField("invite", inviteIDText).Warn("Failed to store evaluation result")
		return
	}

	allowResults := test.AllowInterviewerResult
	if inv.AllowInterviewerResults != nil {
		allowResults = *inv.AllowInterviewerResults
	}
	if allowResults {
		if err := c.sendResultEmail(inv, test, overallScore, result.Summary, responseCriteria); err != nil {
			log4v.WithError(err).WithField("invite", inviteIDText).Warn("Failed to send evaluation email")
		}
	}
}

// sendResultEmail builds a concise plain-text result summary for candidates.
//
// The payload intentionally mirrors persisted evaluation output (overall score,
// summary, per-criterion scores) so candidate-facing communication stays aligned
// with panel-visible results and avoids introducing a second interpretation path.
func (c *EvaluationConsumer) sendResultEmail(inv *candidateinvite.CandidateInvite, test *testtemplate.TestTemplate, overallScore float64, summary string, criteria []storedCriterion) error {
	if c.mailer == nil {
		return fmt.Errorf("mailer not configured")
	}

	subject := fmt.Sprintf("Your %s interview results", test.Name)
	builder := strings.Builder{}
	builder.WriteString("Hello,\n\n")
	builder.WriteString(fmt.Sprintf("Your interview results for %s are ready.\n\n", test.Name))
	builder.WriteString(fmt.Sprintf("Overall score: %.1f/5.0\n\n", overallScore))
	if strings.TrimSpace(summary) != "" {
		builder.WriteString("Summary:\n")
		builder.WriteString(summary)
		builder.WriteString("\n\n")
	}
	if len(criteria) > 0 {
		builder.WriteString("Criteria:\n")
		for _, item := range criteria {
			builder.WriteString(fmt.Sprintf("- %s: %.1f/5.0\n", item.Name, item.Score))
		}
		builder.WriteString("\n")
	}
	builder.WriteString("Thank you,\nAPADCode Team\n")

	return c.mailer.Send([]string{inv.CandidateEmail}, subject, builder.String())
}
