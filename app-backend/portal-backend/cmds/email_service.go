package cmd

import (
	"context"
	"errors"
	"fmt"
	"os/signal"
	"syscall"

	"github.com/spf13/cobra"

	emailservice "github.com/apadlab/portal-backend/email_service"
	"github.com/apadlab/portal-backend/email_service/consumers"
	"github.com/apadlab/portal-backend/models"
	"github.com/apadlab/portal-backend/pkg/log4v"
	"github.com/apadlab/portal-backend/pkg/mail"
	"github.com/apadlab/portal-backend/pkg/mongo"
	"github.com/apadlab/portal-backend/pkg/rmq"
)

var emailServiceCmd = &cobra.Command{
	Use:   "email-service",
	Short: "Email service for portal invites",
	RunE: func(cmd *cobra.Command, args []string) error {
		ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
		defer stop()

		if err := mongo.Init(); err != nil {
			return fmt.Errorf("init mongo: %w", err)
		}
		defer func() {
			if err := mongo.Close(); err != nil {
				log4v.WithError(err).Warn("failed to close mongo")
			}
		}()

		if err := models.EnsureIndexes(ctx); err != nil {
			return fmt.Errorf("ensure indexes: %w", err)
		}

		rmq.Init()
		defer func() {
			if err := rmq.Close(); err != nil {
				log4v.WithError(err).Warn("failed to close rmq")
			}
		}()

		mailer, err := mail.NewNoReplyMailerFromEnv()
		if err != nil {
			return fmt.Errorf("init invite mailer: %w", err)
		}

		log4v.Info("Email service started")
		inviteConsumer := consumers.NewInviteEmailConsumer(mailer)
		candidateInviteConsumer := consumers.NewCandidateInviteEmailConsumer(mailer)
		if err := emailservice.NewService(inviteConsumer, candidateInviteConsumer).Run(ctx); err != nil && !errors.Is(err, context.Canceled) {
			return fmt.Errorf("email service stopped: %w", err)
		}
		log4v.Info("Email service stopped")
		return nil
	},
}

func init() {
	rootCmd.AddCommand(emailServiceCmd)
}
