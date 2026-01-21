import { Navigate, Route, Routes } from 'react-router-dom'
import { authRoutes } from './auth/routes'
import WorkspaceChooserPage from '../modules/workspaces/pages/WorkspaceChooserPage'
import WorkspaceHomePage from '../modules/workspaces/pages/WorkspaceHomePage'
import RequireAuth from './RequireAuth'
import { authState } from '../state/auth'

const AppRoutes = () => {
  const hasToken = !!authState.getToken()

  return (
    <Routes>
      <Route index element={<Navigate to={hasToken ? '/workspaces' : '/auth/signin'} replace />} />
      {authRoutes}
      <Route
        path="/workspaces"
        element={
          <RequireAuth>
            <WorkspaceChooserPage />
          </RequireAuth>
        }
      />
      <Route
        path="/workspaces/new"
        element={
          <RequireAuth>
            <WorkspaceChooserPage />
          </RequireAuth>
        }
      />
      <Route
        path="/:workspaceSlug/*"
        element={
          <RequireAuth>
            <WorkspaceHomePage />
          </RequireAuth>
        }
      />
      <Route path="/" element={<Navigate to={hasToken ? '/workspaces' : '/auth/signin'} replace />} />
      <Route path="*" element={<Navigate to={hasToken ? '/workspaces' : '/auth/signin'} replace />} />
    </Routes>
  )
}

export default AppRoutes
