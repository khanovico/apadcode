package redis

import (
	"errors"
	"strings"
)

const workspacePrefix = "workspace"

// Key builds a Redis key from non-empty parts.
// Example: Key("room", "abc", "state") -> "room:abc:state".
func Key(parts ...string) (string, error) {
	clean := make([]string, 0, len(parts))
	for _, part := range parts {
		part = strings.TrimSpace(part)
		if part == "" {
			return "", errors.New("redis key part cannot be empty")
		}
		clean = append(clean, part)
	}
	if len(clean) == 0 {
		return "", errors.New("redis key must include at least one part")
	}
	return strings.Join(clean, ":"), nil
}

// WorkspaceKey builds a Redis key prefixed with the workspace namespace.
// Example: WorkspaceKey("ws123", "session", "abc") -> "workspace:ws123:session:abc".
func WorkspaceKey(workspaceID string, parts ...string) (string, error) {
	workspaceID = strings.TrimSpace(workspaceID)
	if workspaceID == "" {
		return "", errors.New("workspaceID is required for redis keys")
	}

	prefix := append([]string{workspacePrefix, workspaceID}, parts...)
	return Key(prefix...)
}
