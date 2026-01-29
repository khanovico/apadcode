package cmd

import (
	"context"
	"errors"
	"fmt"
	"os/signal"
	"syscall"

	"github.com/spf13/cobra"

	evaluationservice "github.com/apadlab/portal-backend/evaluation_service"
	"github.com/apadlab/portal-backend/evaluation_service/consumers"
	"github.com/apadlab/portal-backend/models"
	"github.com/apadlab/portal-backend/pkg/log4v"
	"github.com/apadlab/portal-backend/pkg/mail"
	"github.com/apadlab/portal-backend/pkg/mongo"
	"github.com/apadlab/portal-backend/pkg/openai"
	"github.com/apadlab/portal-backend/pkg/rmq"
	"github.com/apadlab/portal-backend/pkg/s3"
)

var evaluationServiceCmd = &cobra.Command{
	Use:   "evaluation-service",
	Short: "Evaluation service for candidate invites",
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

		if err := openai.Init(); err != nil {
			log4v.WithError(err).Warn("Failed to initialize OpenAI (evaluation features will be disabled)")
		}

		if err := s3.Init(); err != nil {
			log4v.WithError(err).Warn("Failed to initialize S3 (transcript downloads will fail)")
		}

		rmq.Init()
		defer func() {
			if err := rmq.Close(); err != nil {
				log4v.WithError(err).Warn("failed to close rmq")
			}
		}()

		mailer, err := mail.NewNoReplyMailerFromEnv()
		if err != nil {
			log4v.WithError(err).Warn("No-reply mailer not configured; evaluation emails disabled")
			mailer = nil
		}

		log4v.Info("Evaluation service started")
		consumer := consumers.NewEvaluationConsumer(mailer)
		if err := evaluationservice.NewService(consumer).Run(ctx); err != nil && !errors.Is(err, context.Canceled) {
			return fmt.Errorf("evaluation service stopped: %w", err)
		}
		log4v.Info("Evaluation service stopped")
		return nil
	},
}

func init() {
	rootCmd.AddCommand(evaluationServiceCmd)
}
