const AUTH_ROUTE_SEGMENTS_DEF = {
  signIn: 'signin',
  signUp: 'signup',
  acceptInvite: 'accept-invite',
} as const

export const APP_ROUTE_PATHS = {
  auth: '/auth',
  workspaces: '/workspaces',
  workspacesNew: '/workspaces/new',
  workspaceApp: '/:workspaceSlug/*',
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

const buildWorkspacePath = (slug: string, path: string) => `/${slug}${path}`

export const WORKSPACE_BREADCRUMB_LABELS = Object.fromEntries(
  Object.values(WORKSPACE_ROUTE_DEFS).map((item) => [item.path, item.label]),
) as Record<string, string>

export const WORKSPACE_ROOT_LABEL = 'Dashboard'

export const WORKSPACE_ROUTES = {
  dashboard: (slug: string) => `/${slug}`,
  users: (slug: string) => buildWorkspacePath(slug, WORKSPACE_ROUTE_DEFS.users.path),
  inviteMember: (slug: string) => buildWorkspacePath(slug, WORKSPACE_ROUTE_DEFS.usersInvite.path),
  problems: (slug: string) => buildWorkspacePath(slug, WORKSPACE_ROUTE_DEFS.problems.path),
  problemsList: (slug: string) => buildWorkspacePath(slug, WORKSPACE_ROUTE_DEFS.problemsList.path),
  problemsEditor: (slug: string, id?: string) =>
    id
      ? `${buildWorkspacePath(slug, WORKSPACE_ROUTE_DEFS.problemsEditor.path)}/${id}`
      : buildWorkspacePath(slug, WORKSPACE_ROUTE_DEFS.problemsEditor.path),
  tests: (slug: string) => buildWorkspacePath(slug, WORKSPACE_ROUTE_DEFS.tests.path),
  testInvite: (slug: string, testId: string) => `${buildWorkspacePath(slug, WORKSPACE_ROUTE_DEFS.tests.path)}/${testId}/invite`,
  results: (slug: string) => buildWorkspacePath(slug, WORKSPACE_ROUTE_DEFS.results.path),
  settings: (slug: string) => buildWorkspacePath(slug, WORKSPACE_ROUTE_DEFS.settings.path),
} as const

export type WorkspaceRouteKey = keyof typeof WORKSPACE_ROUTES
