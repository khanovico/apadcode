package cmd

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/spf13/cobra"
	"go.mongodb.org/mongo-driver/bson/primitive"

	"github.com/apadlab/portal-backend/models/candidateinvite"
	"github.com/apadlab/portal-backend/models/workspace"
	"github.com/apadlab/portal-backend/pkg/mongo"
)

var (
	deleteCandidateInvitesWorkspaceID string
	deleteCandidateInvitesApply       bool
)

var deleteCandidateInvitesCmd = &cobra.Command{
	Use:   "delete-candidate-invites",
	Short: "Delete all candidate_invites for a workspace",
	RunE: func(cmd *cobra.Command, args []string) error {
		workspaceIDHex := strings.TrimSpace(deleteCandidateInvitesWorkspaceID)
		if workspaceIDHex == "" {
			return errors.New("--workspace-id is required")
		}

		workspaceID, err := primitive.ObjectIDFromHex(workspaceIDHex)
		if err != nil {
			return fmt.Errorf("invalid workspace id: %w", err)
		}

		ctx := context.Background()
		if err := mongo.Init(); err != nil {
			return fmt.Errorf("init mongo: %w", err)
		}
		defer func() {
			_ = mongo.Close()
		}()

		ws, err := workspace.FindByID(ctx, workspaceID)
		if err != nil {
			return fmt.Errorf("find workspace: %w", err)
		}
		if ws == nil {
			return fmt.Errorf("workspace not found: %s", workspaceID.Hex())
		}

		count, err := candidateinvite.CountByWorkspace(ctx, workspaceID)
		if err != nil {
			return fmt.Errorf("count candidate_invites: %w", err)
		}

		fmt.Printf(
			"workspace=%s slug=%s candidate_invites=%d apply=%t\n",
			workspaceID.Hex(),
			ws.Slug,
			count,
			deleteCandidateInvitesApply,
		)

		if !deleteCandidateInvitesApply {
			fmt.Println("dry-run complete (no deletes). Re-run with --apply to delete candidate_invites.")
			return nil
		}

		deleted, err := candidateinvite.DeleteByWorkspace(ctx, workspaceID)
		if err != nil {
			return fmt.Errorf("delete candidate_invites: %w", err)
		}

		fmt.Printf(
			"deleted candidate_invites workspace=%s deleted=%d\n",
			workspaceID.Hex(),
			deleted,
		)
		return nil
	},
}

func init() {
	deleteCandidateInvitesCmd.Flags().StringVar(
		&deleteCandidateInvitesWorkspaceID,
		"workspace-id",
		"",
		"Workspace ID whose candidate_invites should be deleted",
	)
	deleteCandidateInvitesCmd.Flags().BoolVar(
		&deleteCandidateInvitesApply,
		"apply",
		false,
		"Apply the deletion (default is dry-run)",
	)

	rootCmd.AddCommand(deleteCandidateInvitesCmd)
}
