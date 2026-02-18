const AUTH_ROUTE_SEGMENTS_DEF = {
  signIn: 'signin',
  signUp: 'signup',
  acceptInvite: 'accept-invite',
} as const

export const APP_ROUTE_PATHS = {
  auth: '/auth',
  workspaces: '/workspaces',
  workspacesNew: '/workspaces/new',
  workspaceApp: '/:workspaceId/*',
} as const

export const AUTH_ROUTES = {
  signIn: `${APP_ROUTE_PATHS.auth}/${AUTH_ROUTE_SEGMENTS_DEF.signIn}`,
  signUp: `${APP_ROUTE_PATHS.auth}/${AUTH_ROUTE_SEGMENTS_DEF.signUp}`,
  acceptInvite: `${APP_ROUTE_PATHS.auth}/${AUTH_ROUTE_SEGMENTS_DEF.acceptInvite}`,
} as const

export const AUTH_ROUTE_SEGMENTS = AUTH_ROUTE_SEGMENTS_DEF

const WORKSPACE_ROUTE_DEFS = {
  users: { path: '/users', label: 'Users' },
  usersInvite: { path: '/users/invite', label: 'Invite new member' },
  problems: { path: '/problems', label: 'Problems' },
  problemsList: { path: '/problems/list', label: 'List' },
  problemsEditor: { path: '/problems/editor', label: 'Editor' },
  tests: { path: '/tests', label: 'Tests' },
  results: { path: '/results', label: 'Results' },
  settings: { path: '/settings', label: 'Settings' },
} as const

const buildWorkspacePath = (workspaceId: string, path: string) => `/${workspaceId}${path}`

export const WORKSPACE_BREADCRUMB_LABELS = Object.fromEntries(
  Object.values(WORKSPACE_ROUTE_DEFS).map((item) => [item.path, item.label]),
) as Record<string, string>

export const WORKSPACE_ROOT_LABEL = 'Dashboard'

export const WORKSPACE_ROUTES = {
  dashboard: (workspaceId: string) => `/${workspaceId}`,
  users: (workspaceId: string) => buildWorkspacePath(workspaceId, WORKSPACE_ROUTE_DEFS.users.path),
  inviteMember: (workspaceId: string) => buildWorkspacePath(workspaceId, WORKSPACE_ROUTE_DEFS.usersInvite.path),
  problems: (workspaceId: string) => buildWorkspacePath(workspaceId, WORKSPACE_ROUTE_DEFS.problems.path),
  problemsList: (workspaceId: string) => buildWorkspacePath(workspaceId, WORKSPACE_ROUTE_DEFS.problemsList.path),
  problemsEditor: (workspaceId: string, id?: string) =>
    id
      ? `${buildWorkspacePath(workspaceId, WORKSPACE_ROUTE_DEFS.problemsEditor.path)}/${id}`
      : buildWorkspacePath(workspaceId, WORKSPACE_ROUTE_DEFS.problemsEditor.path),
  tests: (workspaceId: string) => buildWorkspacePath(workspaceId, WORKSPACE_ROUTE_DEFS.tests.path),
  testInvite: (workspaceId: string, testId: string) => `${buildWorkspacePath(workspaceId, WORKSPACE_ROUTE_DEFS.tests.path)}/${testId}/invite`,
  results: (workspaceId: string) => buildWorkspacePath(workspaceId, WORKSPACE_ROUTE_DEFS.results.path),
  resultDetail: (workspaceId: string, resultId: string) =>
    `${buildWorkspacePath(workspaceId, WORKSPACE_ROUTE_DEFS.results.path)}/${resultId}`,
  resultProcess: (workspaceId: string, resultId: string) =>
    `${buildWorkspacePath(workspaceId, WORKSPACE_ROUTE_DEFS.results.path)}/${resultId}/process`,
  settings: (workspaceId: string) => buildWorkspacePath(workspaceId, WORKSPACE_ROUTE_DEFS.settings.path),
} as const

export type WorkspaceRouteKey = keyof typeof WORKSPACE_ROUTES
