import { Route } from 'react-router-dom'
import { APP_ROUTE_PATHS } from '@consts/routePaths'
import { problemRoutes } from '@modules/workspaces/sections/problems/routes'
import { userRoutes } from '@modules/workspaces/sections/users/routes'
import SettingsListPage from '@modules/workspaces/sections/settings/SettingsListPage'
import WorkspaceDashboardPage from '@modules/workspaces/sections/dashboard/DashboardPage'
import InterviewProcessPage from '@modules/workspaces/sections/results/InterviewProcessPage'
import ResultDetailPage from '@modules/workspaces/sections/results/ResultDetailPage'
import ResultsListPage from '@modules/workspaces/sections/results/ResultsListPage'
import TestEditorPage from '@modules/workspaces/sections/tests/TestEditorPage'
import TestInvitePage from '@modules/workspaces/sections/tests/TestInvitePage'
import TestsListPage from '@modules/workspaces/sections/tests/TestsListPage'
import WorkspaceLayout from '@modules/workspaces/layouts/WorkspaceLayout'
import RequireAuth from '../RequireAuth'

export const workspaceAppRoutes = (
  <Route element={<RequireAuth />}>
    <Route path={APP_ROUTE_PATHS.workspaceApp} element={<WorkspaceLayout />}>
      <Route index element={<WorkspaceDashboardPage />} />
      {userRoutes}
      {problemRoutes}
      <Route path="tests" element={<TestsListPage />} />
      <Route path="tests/new" element={<TestEditorPage />} />
      <Route path="tests/:testId/invite" element={<TestInvitePage />} />
      <Route path="tests/:testId" element={<TestEditorPage />} />
      <Route path="results" element={<ResultsListPage />} />
      <Route path="results/:resultId" element={<ResultDetailPage />} />
      <Route path="results/:resultId/process" element={<InterviewProcessPage />} />
      <Route path="settings" element={<SettingsListPage />} />
    </Route>
  </Route>
)
