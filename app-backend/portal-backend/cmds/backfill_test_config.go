package cmd

import (
	"context"
	"errors"
	"fmt"

	"github.com/spf13/cobra"

	"github.com/apadlab/portal-backend/models"
	"github.com/apadlab/portal-backend/models/testconfig"
	"github.com/apadlab/portal-backend/models/workspace"
	"github.com/apadlab/portal-backend/pkg/log4v"
	"github.com/apadlab/portal-backend/pkg/mongo"
)

var backfillTestConfigCmd = &cobra.Command{
	Use:   "backfill-test-config",
	Short: "Populate default test configs for workspaces without one",
	RunE: func(cmd *cobra.Command, args []string) error {
		log4v.Init()
		ctx := context.Background()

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

		workspaceIDs, err := workspace.ListAllIDs(ctx)
		if err != nil {
			return fmt.Errorf("list workspaces: %w", err)
		}

		var created int
		var skipped int
		for _, workspaceID := range workspaceIDs {
			cfg, err := testconfig.FindByWorkspaceID(ctx, workspaceID)
			if err != nil {
				log4v.WithError(err).WithField("workspaceId", workspaceID.Hex()).Warn("failed to load test config")
				continue
			}
			if cfg != nil {
				skipped++
				continue
			}

			defaultCfg := testconfig.DefaultConfig(workspaceID)
			if err := testconfig.Create(ctx, defaultCfg); err != nil {
				if errors.Is(err, testconfig.ErrConfigExists) {
					skipped++
					continue
				}
				log4v.WithError(err).WithField("workspaceId", workspaceID.Hex()).Warn("failed to create test config")
				continue
			}
			created++
		}

		fmt.Printf(
			"test_config backfill completed: created=%d skipped=%d total=%d\n",
			created,
			skipped,
			len(workspaceIDs),
		)
		return nil
	},
}

func init() {
	rootCmd.AddCommand(backfillTestConfigCmd)
}
