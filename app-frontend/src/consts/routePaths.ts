export const WORKSPACE_ROUTES = {
  dashboard: (slug: string) => `/${slug}`,
  users: (slug: string) => `/${slug}/users`,
  inviteMember: (slug: string) => `/${slug}/users/invite`,
  problems: (slug: string) => `/${slug}/problems`,
  problemsList: (slug: string) => `/${slug}/problems/list`,
  problemsEditor: (slug: string, id?: string) => (id ? `/${slug}/problems/editor/${id}` : `/${slug}/problems/editor`),
  tests: (slug: string) => `/${slug}/tests`,
  results: (slug: string) => `/${slug}/results`,
  settings: (slug: string) => `/${slug}/settings`,
} as const

export type WorkspaceRouteKey = keyof typeof WORKSPACE_ROUTES
