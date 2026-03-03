package models

import (
	"context"
	"fmt"

	"github.com/apadlab/portal-backend/models/candidatefeedback"
	"github.com/apadlab/portal-backend/models/candidateinvite"
	"github.com/apadlab/portal-backend/models/invite"
	"github.com/apadlab/portal-backend/models/membership"
	"github.com/apadlab/portal-backend/models/testconfig"
	"github.com/apadlab/portal-backend/models/testtemplate"
	"github.com/apadlab/portal-backend/models/user"
	"github.com/apadlab/portal-backend/models/workspace"
)

// EnsureIndexes applies required Mongo indexes for core collections.
func EnsureIndexes(ctx context.Context) error {
	if err := user.EnsureIndexes(ctx); err != nil {
		return fmt.Errorf("user indexes: %w", err)
	}
	if err := workspace.EnsureIndexes(ctx); err != nil {
		return fmt.Errorf("workspace indexes: %w", err)
	}
	if err := membership.EnsureIndexes(ctx); err != nil {
		return fmt.Errorf("membership indexes: %w", err)
	}
	if err := invite.EnsureIndexes(ctx); err != nil {
		return fmt.Errorf("invite indexes: %w", err)
	}
	if err := testconfig.EnsureIndexes(ctx); err != nil {
		return fmt.Errorf("test config indexes: %w", err)
	}
	if err := testtemplate.EnsureIndexes(ctx); err != nil {
		return fmt.Errorf("test indexes: %w", err)
	}
	if err := candidateinvite.EnsureIndexes(ctx); err != nil {
		return fmt.Errorf("candidate invite indexes: %w", err)
	}
	if err := candidatefeedback.EnsureIndexes(ctx); err != nil {
		return fmt.Errorf("candidate feedback indexes: %w", err)
	}
	return nil
}
