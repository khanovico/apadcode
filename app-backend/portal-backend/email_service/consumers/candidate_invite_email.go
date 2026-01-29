package consumers

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"time"

	amqp "github.com/rabbitmq/amqp091-go"
	"go.mongodb.org/mongo-driver/bson/primitive"

	"github.com/apadlab/portal-backend/models/candidateinvite"
	"github.com/apadlab/portal-backend/models/queues"
	"github.com/apadlab/portal-backend/models/testtemplate"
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

	if err := c.sendCandidateInviteEmail(inv, test); err != nil {
		return err
	}

	if err := candidateinvite.UpdateStatus(ctx, inviteID, workspaceID, candidateinvite.StatusPending); err != nil {
		log4v.WithError(err).WithField("inviteId", job.InviteID).Warn("failed to update candidate invite status to pending")
	}

	return nil
}

func (c *CandidateInviteEmailConsumer) sendCandidateInviteEmail(inv *candidateinvite.CandidateInvite, test *testtemplate.TestTemplate) error {
	if c.mailer == nil {
		return fmt.Errorf("mailer not configured")
	}

	link := buildCandidateInviteLink(inv.InviteCode)
	subject := fmt.Sprintf("You're invited to %s", test.Name)
	body := strings.Builder{}
	body.WriteString("Hello,\n\n")
	body.WriteString(fmt.Sprintf("You have been invited to take the %s interview.\n\n", test.Name))
	if link != "" {
		body.WriteString(fmt.Sprintf("Use this link to start: %s\n\n", link))
	} else {
		body.WriteString(fmt.Sprintf("Use this invite code to start: %s\n\n", inv.InviteCode))
	}
	body.WriteString(fmt.Sprintf("This invite was sent on %s.\n\n", time.Now().UTC().Format(time.RFC1123)))
	body.WriteString("Thanks,\nAPADCode Team\n")

	return c.mailer.Send([]string{inv.CandidateEmail}, subject, body.String())
}

func buildCandidateInviteLink(inviteCode string) string {
	base := strings.TrimSpace(os.Getenv("PANEL_FRONTEND_URL"))
	if base == "" {
		return ""
	}
	return fmt.Sprintf("%s/%s", strings.TrimSuffix(base, "/"), strings.TrimSpace(inviteCode))
}
