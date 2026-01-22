package auth

import "github.com/apadlab/portal-backend/models/permissions"

// BuildPermsForRole returns the permission list for a given role.
func BuildPermsForRole(role string) []string {
	return permissions.List(role)
}
