import { Route } from 'react-router-dom'
import RequireAuth from '../RequireAuth'
import WorkspaceChooserPage from '../../modules/workspaces/pages/WorkspaceChooserPage'

export const workspaceRoutes = (
  <Route element={<RequireAuth />}>
    <Route path="/workspaces" element={<WorkspaceChooserPage />} />
    <Route path="/workspaces/new" element={<WorkspaceChooserPage />} />
  </Route>
)
