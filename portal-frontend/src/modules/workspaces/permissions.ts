const rolePermissions: Record<string, string[]> = {
  owner: ['invite', 'manage_users', 'manage_tests', 'manage_results', 'view', 'test.edit', 'test.manage', 'workspace.manage'],
  admin: ['invite', 'manage_users', 'manage_tests', 'manage_results', 'view', 'test.edit', 'test.manage', 'workspace.manage'],
  member: ['view'],
}

export const hasPermission = (role: string, perm: string) => {
  const perms = rolePermissions[role] || []
  return perms.includes(perm)
}
