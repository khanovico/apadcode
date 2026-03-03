package slack

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"strings"
	"time"
)

type Notifier struct {
	webhookURL string
	httpClient *http.Client
}

type TestFinishedMessage struct {
	WorkspaceID string
	InviteID    string
	TestID      string
	TestName    string

	CandidateName  string
	CandidateEmail string

	OverallScore float64
	Summary      string
	FinishedAt   time.Time
}

type InterviewFinishedMessage struct {
	WorkspaceID string
	InviteID    string
	TestID      string
	TestName    string
	RoomName    string

	CandidateName  string
	CandidateEmail string

	FinishedAt time.Time
}

type webhookPayload struct {
	Text string `json:"text"`
}

const defaultSlackWebhookURL = "https://hooks.slack.com/services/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"
const defaultMentionUserID = "U0ADXB4C31A"

func NewNotifierFromEnv() (*Notifier, error) {
	webhookURL := strings.TrimSpace(os.Getenv("SLACK_WEBHOOK_URL"))
	if webhookURL == "" {
		webhookURL = defaultSlackWebhookURL
	}
	return &Notifier{
		webhookURL: webhookURL,
		httpClient: &http.Client{Timeout: 10 * time.Second},
	}, nil
}

func (n *Notifier) SendTestFinished(ctx context.Context, msg TestFinishedMessage) error {
	if n == nil {
		return fmt.Errorf("slack notifier is nil")
	}

	summary := strings.TrimSpace(msg.Summary)
	if summary == "" {
		summary = "N/A"
	}
	if len(summary) > 300 {
		summary = summary[:300] + "..."
	}
	summary = strings.ReplaceAll(summary, "\r\n", "\n")
	summary = strings.ReplaceAll(summary, "\r", "\n")
	summary = strings.ReplaceAll(summary, "\n", "\n> ")

	candidate := strings.TrimSpace(msg.CandidateName)
	if candidate == "" {
		candidate = strings.TrimSpace(msg.CandidateEmail)
	}

	text := fmt.Sprintf(
		"<@%s>\n*Candidate Test Finished*\n\n*Candidate*\n• *Name:* %s\n• *Email:* %s\n\n*Assessment*\n• *Test:* %s\n• *Overall Score:* *%.1f/5.0*\n• *Finished At:* %s\n\n*References*\n• *Workspace:* `%s`\n• *Invite:* `%s`\n• *Test ID:* `%s`\n\n*Summary*\n> %s",
		defaultMentionUserID,
		candidate,
		msg.CandidateEmail,
		msg.TestName,
		msg.OverallScore,
		msg.FinishedAt.UTC().Format(time.RFC3339),
		msg.WorkspaceID,
		msg.InviteID,
		msg.TestID,
		summary,
	)

	body, err := json.Marshal(webhookPayload{Text: text})
	if err != nil {
		return fmt.Errorf("marshal slack payload: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, n.webhookURL, bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf("build slack request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := n.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("post slack webhook: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("slack webhook returned status %d", resp.StatusCode)
	}
	return nil
}

func (n *Notifier) SendInterviewFinished(ctx context.Context, msg InterviewFinishedMessage) error {
	if n == nil {
		return fmt.Errorf("slack notifier is nil")
	}

	candidate := strings.TrimSpace(msg.CandidateName)
	if candidate == "" {
		candidate = strings.TrimSpace(msg.CandidateEmail)
	}

	testName := strings.TrimSpace(msg.TestName)
	if testName == "" {
		testName = "N/A"
	}
	roomName := strings.TrimSpace(msg.RoomName)
	if roomName == "" {
		roomName = "N/A"
	}

	text := fmt.Sprintf(
		"<@%s>\n*Interview Finished*\n\n*Candidate*\n• *Name:* %s\n• *Email:* %s\n\n*Session*\n• *Test:* %s\n• *Finished At:* %s\n• *Room:* `%s`\n\n*References*\n• *Workspace:* `%s`\n• *Invite:* `%s`\n• *Test ID:* `%s`",
		defaultMentionUserID,
		candidate,
		msg.CandidateEmail,
		testName,
		msg.FinishedAt.UTC().Format(time.RFC3339),
		roomName,
		msg.WorkspaceID,
		msg.InviteID,
		msg.TestID,
	)

	body, err := json.Marshal(webhookPayload{Text: text})
	if err != nil {
		return fmt.Errorf("marshal slack payload: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, n.webhookURL, bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf("build slack request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := n.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("post slack webhook: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("slack webhook returned status %d", resp.StatusCode)
	}
	return nil
}
