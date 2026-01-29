package consumers

import (
	"context"
	"encoding/json"
	"fmt"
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

	inv, err = waitForTranscript(ctx, inviteID, workspaceID, inv)
	if err != nil {
		return err
	}
	if inv.Transcript == "" {
		_ = candidateinvite.UpdateResultStatusAndEvaluation(ctx, inviteID, workspaceID, map[string]interface{}{
			"error": map[string]interface{}{
				"stage":       "wait_evaluating_timeout",
				"message":     "Timed out waiting for transcript upload",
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

	overallScore := evaluation.ComputeOverallScore(result.Criteria)
	responseCriteria := mergeCriteriaWithScores(criteria, result.Criteria)
	storedResult := map[string]interface{}{
		"criteria":      responseCriteria,
		"summary":       result.Summary,
		"overall_score": overallScore,
	}

	if err := candidateinvite.UpdateResultStatusAndEvaluation(ctx, inviteID, workspaceID, storedResult, candidateinvite.StatusFinished, candidateinvite.EvaluationStatusSucceeded); err != nil {
		log4v.WithError(err).WithField("invite", job.InviteID).Warn("Failed to store evaluation result")
	}

	allowResults := test.AllowInterviewerResult
	if inv.AllowInterviewerResults != nil {
		allowResults = *inv.AllowInterviewerResults
	}

	if allowResults {
		if err := c.sendResultEmail(inv, test, overallScore, result.Summary, responseCriteria); err != nil {
			log4v.WithError(err).WithField("invite", job.InviteID).Warn("Failed to send evaluation email")
		}
	}

	return nil
}

type storedCriterion struct {
	ID          string  `bson:"id" json:"id"`
	Name        string  `bson:"name" json:"name"`
	Description string  `bson:"description,omitempty" json:"description,omitempty"`
	Score       float64 `bson:"score" json:"score"`
	Reason      string  `bson:"reason" json:"reason"`
}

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

func waitForTranscript(ctx context.Context, inviteID, workspaceID primitive.ObjectID, inv *candidateinvite.CandidateInvite) (*candidateinvite.CandidateInvite, error) {
	waitMax := 240
	waitDelay := 500 * time.Millisecond

	for attempt := 0; attempt < waitMax; attempt++ {
		latest, err := candidateinvite.FindByID(ctx, inviteID, workspaceID)
		if err == nil && latest != nil {
			inv = latest
		}
		if inv.Status == candidateinvite.StatusFinished && inv.Result != nil {
			return inv, nil
		}
		if inv.Status == candidateinvite.StatusFailed {
			return inv, nil
		}
		if inv.Transcript != "" {
			return inv, nil
		}
		time.Sleep(waitDelay)
	}

	return inv, nil
}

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
