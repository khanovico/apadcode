export type WorkspaceNavItem = {
  label: string
  to: string
  exact?: boolean
  children?: WorkspaceNavItem[]
}

export const buildWorkspaceNav = (workspaceId: string): WorkspaceNavItem[] => {
  return [
    { label: 'Dashboard', to: WORKSPACE_ROUTES.dashboard(workspaceId), exact: true },
    { label: 'Users', to: WORKSPACE_ROUTES.users(workspaceId) },
    {
      label: 'Problems',
      to: WORKSPACE_ROUTES.problems(workspaceId),
      children: [
        { label: 'List', to: WORKSPACE_ROUTES.problemsList(workspaceId) },
        { label: 'Editor', to: WORKSPACE_ROUTES.problemsEditor(workspaceId) },
      ],
    },
    { label: 'Tests', to: WORKSPACE_ROUTES.tests(workspaceId) },
    { label: 'Results', to: WORKSPACE_ROUTES.results(workspaceId) },
    { label: 'Settings', to: WORKSPACE_ROUTES.settings(workspaceId) },
  ]
}
import { WORKSPACE_ROUTES } from '../../consts/routePaths'
