export type WorkspaceNavItem = {
  label: string
  to: string
  exact?: boolean
  children?: WorkspaceNavItem[]
}

export const buildWorkspaceNav = (slug: string): WorkspaceNavItem[] => {
  return [
    { label: 'Dashboard', to: WORKSPACE_ROUTES.dashboard(slug), exact: true },
    { label: 'Users', to: WORKSPACE_ROUTES.users(slug) },
    {
      label: 'Problems',
      to: WORKSPACE_ROUTES.problems(slug),
      children: [
        { label: 'List', to: WORKSPACE_ROUTES.problemsList(slug) },
        { label: 'Editor', to: WORKSPACE_ROUTES.problemsEditor(slug) },
      ],
    },
    { label: 'Tests', to: WORKSPACE_ROUTES.tests(slug) },
    { label: 'Results', to: WORKSPACE_ROUTES.results(slug) },
    { label: 'Settings', to: WORKSPACE_ROUTES.settings(slug) },
  ]
}
import { WORKSPACE_ROUTES } from '../../consts/routePaths'
