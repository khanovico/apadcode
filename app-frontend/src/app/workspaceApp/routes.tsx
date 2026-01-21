import { Route } from 'react-router-dom'
import RequireAuth from '../RequireAuth'
import WorkspaceLayout from '../../modules/workspaces/layouts/WorkspaceLayout'
import WorkspaceDashboardPage from '../../modules/workspaces/sections/dashboard/DashboardPage'
import WorkspaceUsersPage from '../../modules/workspaces/sections/users/UsersPage'
import TestsListPage from '../../modules/workspaces/sections/tests/TestsListPage'
import TestEditorPage from '../../modules/workspaces/sections/tests/TestEditorPage'
import InvitesListPage from '../../modules/workspaces/sections/invites/InvitesListPage'
import InviteEditorPage from '../../modules/workspaces/sections/invites/InviteEditorPage'
import ResultsListPage from '../../modules/workspaces/sections/results/ResultsListPage'
import ResultDetailPage from '../../modules/workspaces/sections/results/ResultDetailPage'
import WorkspaceSettingsPage from '../../modules/workspaces/sections/settings/WorkspaceSettingsPage'
import { problemRoutes } from '../../modules/workspaces/sections/problems/routes'

export const workspaceAppRoutes = (
  <Route element={<RequireAuth />}>
    <Route path="/:workspaceSlug/*" element={<WorkspaceLayout />}>
      <Route index element={<WorkspaceDashboardPage />} />
      <Route path="users" element={<WorkspaceUsersPage />} />
      {problemRoutes}
      <Route path="tests" element={<TestsListPage />} />
      <Route path="tests/new" element={<TestEditorPage />} />
      <Route path="tests/:testId" element={<TestEditorPage />} />
      <Route path="invites" element={<InvitesListPage />} />
      <Route path="invites/new" element={<InviteEditorPage />} />
      <Route path="invites/:inviteId" element={<InviteEditorPage />} />
      <Route path="results" element={<ResultsListPage />} />
      <Route path="results/:resultId" element={<ResultDetailPage />} />
      <Route path="settings" element={<WorkspaceSettingsPage />} />
    </Route>
  </Route>
)
