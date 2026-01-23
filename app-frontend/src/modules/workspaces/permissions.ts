const rolePermissions: Record<string, string[]> = {
  owner: ['invite', 'manage_users', 'manage_tests', 'manage_results', 'view', 'test.edit'],
  admin: ['invite', 'manage_users', 'manage_tests', 'manage_results', 'view', 'test.edit'],
  member: ['view'],
}

export const hasPermission = (role: string, perm: string) => {
  const perms = rolePermissions[role] || []
  return perms.includes(perm)
}
