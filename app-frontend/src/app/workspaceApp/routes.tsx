import { Route } from 'react-router-dom'
import RequireAuth from '../RequireAuth'
import WorkspaceLayout from '../../modules/workspaces/layouts/WorkspaceLayout'
import WorkspaceDashboardPage from '../../modules/workspaces/pages/WorkspaceDashboardPage'
import WorkspaceUsersPage from '../../modules/workspaces/pages/WorkspaceUsersPage'

export const workspaceAppRoutes = (
  <Route element={<RequireAuth />}>
    <Route path="/:workspaceSlug/*" element={<WorkspaceLayout />}>
      <Route index element={<WorkspaceDashboardPage />} />
      <Route path="users" element={<WorkspaceUsersPage />} />
    </Route>
  </Route>
)
