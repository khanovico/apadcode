package consumers

import (
	"context"
	"encoding/json"
	"fmt"
	"html"
	"os"
	"strings"
	"time"

	amqp "github.com/rabbitmq/amqp091-go"
	"go.mongodb.org/mongo-driver/bson/primitive"

	"github.com/apadlab/portal-backend/models/candidateinvite"
	"github.com/apadlab/portal-backend/models/queues"
	"github.com/apadlab/portal-backend/models/testtemplate"
	"github.com/apadlab/portal-backend/models/workspace"
	"github.com/apadlab/portal-backend/pkg/log4v"
	"github.com/apadlab/portal-backend/pkg/rmq"
)

type CandidateInviteEmailConsumer struct {
	mailer NoReplyMailer
}

func NewCandidateInviteEmailConsumer(mailer NoReplyMailer) *CandidateInviteEmailConsumer {
	return &CandidateInviteEmailConsumer{mailer: mailer}
}

func (c *CandidateInviteEmailConsumer) Name() string {
	return "portal-candidate-invite-email"
}

func (c *CandidateInviteEmailConsumer) Queue() string {
	return queues.CandidateInviteEmailQueue
}

func (c *CandidateInviteEmailConsumer) EnsureQueue() error {
	ch, err := rmq.GetChannel()
	if err != nil {
		return err
	}
	defer rmq.CloseChannel(ch)

	_, err = rmq.DeclareQueue(ch, queues.CandidateInviteEmailQueue, true, false, false, false, nil)
	return err
}

func (c *CandidateInviteEmailConsumer) Handle(ctx context.Context, msg amqp.Delivery) error {
	var job queues.CandidateInviteEmailJob
	if err := json.Unmarshal(msg.Body, &job); err != nil {
		log4v.WithError(err).WithField("body", string(msg.Body)).Warn("invalid candidate invite email payload")
		return nil
	}

	if job.InviteID == "" || job.WorkspaceID == "" {
		log4v.WithField("inviteId", job.InviteID).WithField("workspaceId", job.WorkspaceID).Warn("candidate invite payload missing IDs")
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
		log4v.WithField("inviteId", job.InviteID).WithField("workspaceId", job.WorkspaceID).Warn("candidate invite not found for email send")
		return nil
	}

	if inv.Status != candidateinvite.StatusQueued {
		return nil
	}

	test, err := testtemplate.FindByID(ctx, inv.TestID, workspaceID)
	if err != nil {
		return err
	}
	if test == nil {
		log4v.WithField("inviteId", job.InviteID).Warn("test not found for candidate invite email")
		return nil
	}

	workspaceName := "APADCode"
	ws, err := workspace.FindByID(ctx, workspaceID)
	if err != nil {
		log4v.WithError(err).WithField("workspaceId", workspaceID.Hex()).Warn("failed to load workspace for candidate invite email")
	} else if ws != nil {
		name := strings.TrimSpace(ws.Name)
		if name != "" {
			workspaceName = name
		}
	}

	if err := c.sendCandidateInviteEmail(inv, test, workspaceName); err != nil {
		return err
	}

	if err := candidateinvite.UpdateStatus(ctx, inviteID, workspaceID, candidateinvite.StatusPending); err != nil {
		log4v.WithError(err).WithField("inviteId", job.InviteID).Warn("failed to update candidate invite status to pending")
	}

	return nil
}

func (c *CandidateInviteEmailConsumer) sendCandidateInviteEmail(inv *candidateinvite.CandidateInvite, test *testtemplate.TestTemplate, workspaceName string) error {
	if c.mailer == nil {
		return fmt.Errorf("mailer not configured")
	}

	link := buildCandidateInviteLink(inv.InviteCode)
	subject, textBody, htmlBody := buildCandidateInviteEmailContent(inv, test, workspaceName, link, time.Now().UTC())
	return c.mailer.SendRich([]string{inv.CandidateEmail}, subject, textBody, htmlBody)
}

func buildCandidateInviteLink(inviteCode string) string {
	base := strings.TrimSpace(os.Getenv("PANEL_FRONTEND_URL"))
	inviteCode = strings.TrimSpace(inviteCode)
	if base == "" || inviteCode == "" {
		return ""
	}
	return fmt.Sprintf("%s/%s", strings.TrimSuffix(base, "/"), inviteCode)
}

func buildCandidateInviteEmailContent(
	inv *candidateinvite.CandidateInvite,
	test *testtemplate.TestTemplate,
	workspaceName string,
	link string,
	sentAt time.Time,
) (string, string, string) {
	testName := strings.TrimSpace(test.Name)
	if testName == "" {
		testName = "APADCode interview"
	}
	workspaceName = strings.TrimSpace(workspaceName)
	if workspaceName == "" {
		workspaceName = "APADCode"
	}
	inviteCode := strings.TrimSpace(inv.InviteCode)
	sentLabel := sentAt.Format("Mon, 02 Jan 2006 15:04 MST")

	subject := fmt.Sprintf("Interview invitation from %s: %s", workspaceName, testName)

	textBody := strings.Builder{}
	textBody.WriteString("Hello,\n\n")
	textBody.WriteString(fmt.Sprintf("You received an interview invitation from %s.\n", workspaceName))
	textBody.WriteString(fmt.Sprintf("Interview: %s\n\n", testName))
	textBody.WriteString("How to start:\n")
	if link != "" {
		textBody.WriteString(fmt.Sprintf("1) Open this secure link: %s\n", link))
		textBody.WriteString(fmt.Sprintf("2) If needed, enter invite code: %s\n\n", inviteCode))
	} else {
		textBody.WriteString(fmt.Sprintf("1) Open APADCode candidate page\n2) Enter invite code: %s\n\n", inviteCode))
	}
	textBody.WriteString(fmt.Sprintf("Sent: %s\n", sentLabel))
	textBody.WriteString(fmt.Sprintf("Candidate email: %s\n\n", strings.TrimSpace(inv.CandidateEmail)))
	textBody.WriteString("If you were not expecting this message, you can ignore it.\n\n")
	textBody.WriteString("— APADCode Team\n")
	textBody.WriteString("This is an automated no-reply email.")

	escapedTestName := html.EscapeString(testName)
	escapedWorkspaceName := html.EscapeString(workspaceName)
	escapedInviteCode := html.EscapeString(inviteCode)
	escapedSentLabel := html.EscapeString(sentLabel)
	escapedEmail := html.EscapeString(strings.TrimSpace(inv.CandidateEmail))
	escapedLink := html.EscapeString(link)

	ctaBlock := fmt.Sprintf(
		"<div style=\"margin:16px 0 8px;\"><a href=\"%s\" style=\"display:inline-block;padding:10px 16px;background:#2563eb;color:#ffffff;text-decoration:none;font-weight:700;\">Start interview</a></div>",
		escapedLink,
	)
	fallbackLinkLine := fmt.Sprintf("<p style=\"margin:8px 0 0;font-size:13px;color:#475569;word-break:break-all;\">Or open: %s</p>", escapedLink)
	if link == "" {
		ctaBlock = ""
		fallbackLinkLine = ""
	}

	htmlBody := fmt.Sprintf(`<!doctype html>
<html>
  <body style="margin:0;padding:24px;background:#f8fafc;color:#0f172a;font-family:Arial,Helvetica,sans-serif;">
    <table role="presentation" cellpadding="0" cellspacing="0" width="100%%" style="max-width:620px;margin:0 auto;background:#ffffff;border:1px solid #e2e8f0;">
      <tr>
        <td style="padding:18px 20px;border-bottom:1px solid #e2e8f0;">
          <div style="font-size:12px;letter-spacing:.08em;text-transform:uppercase;color:#64748b;">APADCode</div>
          <h2 style="margin:8px 0 0;font-size:20px;line-height:1.3;">Interview Invitation</h2>
        </td>
      </tr>
      <tr>
        <td style="padding:20px;">
          <p style="margin:0 0 6px;">You received an interview invitation from <strong>%s</strong>.</p>
          <p style="margin:0 0 12px;">Interview: <strong>%s</strong></p>
          %s
          %s
          <div style="margin-top:16px;padding:12px;border:1px solid #cbd5e1;background:#f8fafc;">
            <div style="font-size:12px;color:#64748b;text-transform:uppercase;letter-spacing:.06em;margin-bottom:6px;">Invite Code</div>
            <div style="font-size:18px;font-weight:700;letter-spacing:.08em;font-family:ui-monospace, SFMono-Regular, Menlo, monospace;">%s</div>
          </div>
          <p style="margin:14px 0 0;font-size:13px;color:#475569;">Sent: %s</p>
          <p style="margin:4px 0 0;font-size:13px;color:#475569;">Candidate email: %s</p>
          <p style="margin:16px 0 0;font-size:12px;color:#64748b;">If you were not expecting this message, you can ignore it.</p>
        </td>
      </tr>
    </table>
  </body>
</html>`,
		escapedWorkspaceName,
		escapedTestName,
		ctaBlock,
		fallbackLinkLine,
		escapedInviteCode,
		escapedSentLabel,
		escapedEmail,
	)

	return subject, textBody.String(), htmlBody
}
