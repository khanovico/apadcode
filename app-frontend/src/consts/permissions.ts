export const PERMISSIONS = {
  WORKSPACE_MANAGE: 'workspace.manage',
  MEMBER_INVITE: 'member.invite',
  MEMBER_REMOVE: 'member.remove',
  BILLING_UPDATE: 'billing.update',
  CONTENT_EDIT: 'content.edit',
  CONTENT_VIEW: 'content.view',
  DATA_EXPORT: 'data.export',
  TEST_EDIT: 'test.edit',
  TEST_MANAGE: 'test.manage',
} as const

export type Permission = (typeof PERMISSIONS)[keyof typeof PERMISSIONS]
