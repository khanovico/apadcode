package candidateinvite

import (
	"errors"
	"fmt"
	"strings"

	"github.com/google/uuid"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

var ErrInvalidInviteCode = errors.New("invalid invite code")

// GenerateInviteCode prefixes the workspace ID to keep lookups workspace-scoped.
func GenerateInviteCode(workspaceID primitive.ObjectID) string {
	return fmt.Sprintf("%s_%s", workspaceID.Hex(), uuid.NewString())
}

// ParseInviteCode extracts the workspace ID from an invite code.
func ParseInviteCode(inviteCode string) (primitive.ObjectID, error) {
	parts := strings.SplitN(inviteCode, "_", 2)
	if len(parts) != 2 {
		return primitive.ObjectID{}, ErrInvalidInviteCode
	}

	workspaceID, err := primitive.ObjectIDFromHex(parts[0])
	if err != nil {
		return primitive.ObjectID{}, ErrInvalidInviteCode
	}

	return workspaceID, nil
}
