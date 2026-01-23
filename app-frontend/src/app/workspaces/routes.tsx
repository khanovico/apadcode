import { Route } from 'react-router-dom'
import { APP_ROUTE_PATHS } from '@consts/routePaths'
import WorkspaceChooserPage from '@modules/workspaces/pages/WorkspaceChooserPage'
import RequireAuth from '../RequireAuth'

export const workspaceRoutes = (
  <Route element={<RequireAuth />}>
    <Route path={APP_ROUTE_PATHS.workspaces} element={<WorkspaceChooserPage />} />
    <Route path={APP_ROUTE_PATHS.workspacesNew} element={<WorkspaceChooserPage />} />
  </Route>
)
