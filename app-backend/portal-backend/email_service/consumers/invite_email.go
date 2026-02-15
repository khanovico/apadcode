package consumers

import (
	"context"
	"encoding/json"
	"fmt"
	"html"
	"net/url"
	"os"
	"strings"
	"time"

	amqp "github.com/rabbitmq/amqp091-go"
	"go.mongodb.org/mongo-driver/bson/primitive"

	"github.com/apadlab/portal-backend/models/invite"
	"github.com/apadlab/portal-backend/models/queues"
	"github.com/apadlab/portal-backend/models/workspace"
	"github.com/apadlab/portal-backend/pkg/log4v"
	"github.com/apadlab/portal-backend/pkg/rmq"
)

type NoReplyMailer interface {
	Send(to []string, subject, body string) error
	SendRich(to []string, subject, textBody, htmlBody string) error
}

type InviteEmailConsumer struct {
	mailer NoReplyMailer
}

func NewInviteEmailConsumer(mailer NoReplyMailer) *InviteEmailConsumer {
	return &InviteEmailConsumer{mailer: mailer}
}

func (c *InviteEmailConsumer) Name() string {
	return "portal-invite-email"
}

func (c *InviteEmailConsumer) Queue() string {
	return queues.InviteEmailQueue
}

func (c *InviteEmailConsumer) EnsureQueue() error {
	ch, err := rmq.GetChannel()
	if err != nil {
		return err
	}
	defer rmq.CloseChannel(ch)

	_, err = rmq.DeclareQueue(ch, queues.InviteEmailQueue, true, false, false, false, nil)
	return err
}

func (c *InviteEmailConsumer) Handle(ctx context.Context, msg amqp.Delivery) error {
	var job queues.InviteEmailJob
	if err := json.Unmarshal(msg.Body, &job); err != nil {
		log4v.WithError(err).WithField("body", string(msg.Body)).Warn("invalid invite email payload")
		return nil
	}

	if job.InviteID == "" || job.WorkspaceID == "" {
		log4v.WithField("inviteId", job.InviteID).WithField("workspaceId", job.WorkspaceID).Warn("invite email payload missing IDs")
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

	inv, err := invite.FindByID(ctx, inviteID, workspaceID)
	if err != nil {
		if err == invite.ErrInviteNotFound {
			log4v.WithField("inviteId", job.InviteID).WithField("workspaceId", job.WorkspaceID).Warn("invite not found for email send")
			return nil
		}
		return err
	}

	if inv.AcceptedAt != nil || inv.ExpiresAt.Before(time.Now().UTC()) {
		log4v.WithField("inviteId", job.InviteID).Info("invite already accepted or expired; skipping email send")
		return nil
	}

	if inv.Status == invite.StatusSent {
		return nil
	}

	workspaceName := "APADCode"
	ws, err := workspace.FindByID(ctx, workspaceID)
	if err != nil {
		log4v.WithError(err).WithField("workspaceId", workspaceID.Hex()).Warn("failed to load workspace for invite email")
	} else if ws != nil {
		name := strings.TrimSpace(ws.Name)
		if name != "" {
			workspaceName = name
		}
	}

	if err := c.sendInviteEmail(inv, workspaceName); err != nil {
		return err
	}

	if err := invite.UpdateStatus(ctx, inviteID, workspaceID, invite.StatusSent); err != nil {
		log4v.WithError(err).WithField("inviteId", job.InviteID).Warn("failed to update invite status to sent")
	}

	return nil
}

func (c *InviteEmailConsumer) sendInviteEmail(inv *invite.Invite, workspaceName string) error {
	link := buildWorkspaceInviteLink(inv.Token)
	subject, textBody, htmlBody := buildWorkspaceInviteEmailContent(inv, workspaceName, link)
	return c.mailer.SendRich([]string{inv.Email}, subject, textBody, htmlBody)
}

func buildWorkspaceInviteLink(token string) string {
	base := strings.TrimSpace(os.Getenv("PORTAL_FRONTEND_URL"))
	if base == "" {
		return ""
	}
	token = strings.TrimSpace(token)
	if token == "" {
		return ""
	}
	base = strings.TrimSuffix(base, "/")
	return fmt.Sprintf("%s/auth/accept-invite?token=%s", base, url.QueryEscape(token))
}

func buildWorkspaceInviteEmailContent(inv *invite.Invite, workspaceName, link string) (string, string, string) {
	workspaceName = strings.TrimSpace(workspaceName)
	if workspaceName == "" {
		workspaceName = "APADCode"
	}
	role := strings.TrimSpace(inv.Role)
	if role == "" {
		role = "member"
	}
	roleLabel := strings.ToUpper(role[:1]) + strings.ToLower(role[1:])
	expiryLabel := inv.ExpiresAt.UTC().Format("Mon, 02 Jan 2006 15:04 MST")
	token := strings.TrimSpace(inv.Token)

	subject := fmt.Sprintf("You're invited to join %s on APADCode", workspaceName)

	textBody := strings.Builder{}
	textBody.WriteString("Hello,\n\n")
	textBody.WriteString(fmt.Sprintf("You have a workspace invitation from %s on APADCode.\n\n", workspaceName))
	textBody.WriteString("Invitation details:\n")
	textBody.WriteString(fmt.Sprintf("- Workspace: %s\n", workspaceName))
	textBody.WriteString(fmt.Sprintf("- Role: %s\n", roleLabel))
	textBody.WriteString(fmt.Sprintf("- Expires: %s\n\n", expiryLabel))
	textBody.WriteString("Next steps:\n")
	textBody.WriteString("1) Open the invite link.\n")
	textBody.WriteString("2) Sign in (or create an account) with this email.\n")
	textBody.WriteString("3) Accept the invitation to join the workspace.\n\n")
	if link != "" {
		textBody.WriteString(fmt.Sprintf("Accept invite: %s\n\n", link))
	}
	textBody.WriteString(fmt.Sprintf("Invite token: %s\n\n", token))
	textBody.WriteString("If you were not expecting this invite, you can ignore this email.\n\n")
	textBody.WriteString("— APADCode Team\n")
	textBody.WriteString("This is an automated no-reply email.")

	escapedWorkspace := html.EscapeString(workspaceName)
	escapedRole := html.EscapeString(roleLabel)
	escapedExpiry := html.EscapeString(expiryLabel)
	escapedToken := html.EscapeString(token)
	escapedLink := html.EscapeString(link)

	ctaBlock := ""
	linkLine := ""
	if link != "" {
		ctaBlock = fmt.Sprintf(
			"<div style=\"margin:16px 0 8px;\"><a href=\"%s\" style=\"display:inline-block;padding:10px 16px;background:#2563eb;color:#ffffff;text-decoration:none;font-weight:700;\">Review invitation</a></div>",
			escapedLink,
		)
		linkLine = fmt.Sprintf("<p style=\"margin:8px 0 0;font-size:13px;color:#475569;word-break:break-all;\">Or open: %s</p>", escapedLink)
	}

	htmlBody := fmt.Sprintf(`<!doctype html>
<html>
  <body style="margin:0;padding:24px;background:#f8fafc;color:#0f172a;font-family:Arial,Helvetica,sans-serif;">
    <table role="presentation" cellpadding="0" cellspacing="0" width="100%%" style="max-width:620px;margin:0 auto;background:#ffffff;border:1px solid #e2e8f0;">
      <tr>
        <td style="padding:18px 20px;border-bottom:1px solid #e2e8f0;">
          <div style="font-size:12px;letter-spacing:.08em;text-transform:uppercase;color:#64748b;">APADCode</div>
          <h2 style="margin:8px 0 0;font-size:20px;line-height:1.3;">Workspace Invitation</h2>
        </td>
      </tr>
      <tr>
        <td style="padding:20px;">
          <p style="margin:0 0 8px;">You have a workspace invitation from <strong>%s</strong>.</p>
          <div style="margin:0 0 12px;padding:12px;border:1px solid #cbd5e1;background:#f8fafc;">
            <div style="font-size:12px;color:#64748b;text-transform:uppercase;letter-spacing:.06em;margin-bottom:6px;">Invitation Details</div>
            <p style="margin:0 0 4px;"><strong>Workspace:</strong> %s</p>
            <p style="margin:0 0 4px;"><strong>Role:</strong> %s</p>
            <p style="margin:0;"><strong>Expires:</strong> %s</p>
          </div>
          <div style="margin:0 0 12px;padding:12px;border:1px solid #e2e8f0;background:#ffffff;">
            <div style="font-size:12px;color:#64748b;text-transform:uppercase;letter-spacing:.06em;margin-bottom:6px;">Next Steps</div>
            <ol style="margin:0;padding-left:18px;">
              <li style="margin:0 0 4px;">Open the invite link.</li>
              <li style="margin:0 0 4px;">Sign in (or create an account) with this email.</li>
              <li style="margin:0;">Accept the invitation to join the workspace.</li>
            </ol>
          </div>
          %s
          %s
          <div style="margin-top:16px;padding:12px;border:1px solid #cbd5e1;background:#f8fafc;">
            <div style="font-size:12px;color:#64748b;text-transform:uppercase;letter-spacing:.06em;margin-bottom:6px;">Invite Token</div>
            <div style="font-size:15px;font-weight:600;font-family:ui-monospace, SFMono-Regular, Menlo, monospace;word-break:break-all;">%s</div>
          </div>
          <p style="margin:16px 0 0;font-size:12px;color:#64748b;">If you were not expecting this invite, you can ignore this email.</p>
        </td>
      </tr>
    </table>
  </body>
</html>`,
		escapedWorkspace,
		escapedWorkspace,
		escapedRole,
		escapedExpiry,
		ctaBlock,
		linkLine,
		escapedToken,
	)

	return subject, textBody.String(), htmlBody
}
