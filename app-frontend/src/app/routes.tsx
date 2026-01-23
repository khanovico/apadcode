import { Navigate, Route, Routes } from 'react-router-dom'
import { APP_ROUTE_PATHS, AUTH_ROUTES } from '@consts/routePaths'
import { authState } from '@state/auth'
import { authRoutes } from './auth/routes'
import { workspaceAppRoutes } from './workspaceApp/routes'
import { workspaceRoutes } from './workspaces/routes'

const AppRoutes = () => {
  const hasToken = !!authState.getToken()

  return (
    <Routes>
      <Route index element={<Navigate to={hasToken ? APP_ROUTE_PATHS.workspaces : AUTH_ROUTES.signIn} replace />} />
      {authRoutes}
      {workspaceRoutes}
      {workspaceAppRoutes}
      <Route path="/" element={<Navigate to={hasToken ? APP_ROUTE_PATHS.workspaces : AUTH_ROUTES.signIn} replace />} />
      <Route path="*" element={<Navigate to={hasToken ? APP_ROUTE_PATHS.workspaces : AUTH_ROUTES.signIn} replace />} />
    </Routes>
  )
}

export default AppRoutes
