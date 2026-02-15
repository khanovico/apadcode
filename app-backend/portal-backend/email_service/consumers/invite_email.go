package consumers

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"os"
	"strings"
	"time"

	amqp "github.com/rabbitmq/amqp091-go"
	"go.mongodb.org/mongo-driver/bson/primitive"

	"github.com/apadlab/portal-backend/models/invite"
	"github.com/apadlab/portal-backend/models/queues"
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

	if err := c.sendInviteEmail(inv); err != nil {
		return err
	}

	if err := invite.UpdateStatus(ctx, inviteID, workspaceID, invite.StatusSent); err != nil {
		log4v.WithError(err).WithField("inviteId", job.InviteID).Warn("failed to update invite status to sent")
	}

	return nil
}

func (c *InviteEmailConsumer) sendInviteEmail(inv *invite.Invite) error {
	subject := "APADCode portal invite"
	link := buildWorkspaceInviteLink(inv.Token)
	body := fmt.Sprintf(
		"You have been invited to APADCode portal as %s.\n\nUse this link to accept: %s\n",
		inv.Role,
		link,
	)
	if link == "" {
		body = fmt.Sprintf(
			"You have been invited to APADCode portal as %s.\n\nUse this invite token to accept: %s\n",
			inv.Role,
			inv.Token,
		)
	}
	return c.mailer.Send([]string{inv.Email}, subject, body)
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
