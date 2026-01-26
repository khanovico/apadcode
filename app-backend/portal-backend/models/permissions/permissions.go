package permissions

import "github.com/apadlab/portal-backend/models/membership"

const (
	WorkspaceManage = "workspace.manage"
	MemberInvite    = "member.invite"
	MemberRemove    = "member.remove"
	BillingUpdate   = "billing.update"
	ContentEdit     = "content.edit"
	ContentView     = "content.view"
	DataExport      = "data.export"
	TestEdit        = "test.edit"
	TestManage      = "test.manage"
)

var rolePermissions = map[string][]string{
	membership.RoleOwner: {
		WorkspaceManage,
		MemberInvite,
		MemberRemove,
		BillingUpdate,
		ContentEdit,
		ContentView,
		DataExport,
		TestEdit,
		TestManage,
	},
	membership.RoleAdmin: {
		WorkspaceManage,
		MemberInvite,
		MemberRemove,
		ContentEdit,
		ContentView,
		DataExport,
		TestEdit,
		TestManage,
	},
	membership.RoleMember: {
		ContentEdit,
		ContentView,
	},
}

// Has returns true if the given role grants the permission.
func Has(role, perm string) bool {
	perms, ok := rolePermissions[role]
	if !ok {
		return false
	}

	for _, p := range perms {
		if p == perm {
			return true
		}
	}
	return false
}

// List returns the permissions for a role.
func List(role string) []string {
	perms := rolePermissions[role]
	out := make([]string, len(perms))
	copy(out, perms)
	return out
}
