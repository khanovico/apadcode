import { Navigate, Routes, Route } from 'react-router-dom'
import { authRoutes } from './auth/routes'
import { workspaceRoutes } from './workspaces/routes'
import { workspaceAppRoutes } from './workspaceApp/routes'
import { authState } from '../state/auth'

const AppRoutes = () => {
  const hasToken = !!authState.getToken()

  return (
    <Routes>
      <Route index element={<Navigate to={hasToken ? '/workspaces' : '/auth/signin'} replace />} />
      {authRoutes}
      {workspaceRoutes}
      {workspaceAppRoutes}
      <Route path="/" element={<Navigate to={hasToken ? '/workspaces' : '/auth/signin'} replace />} />
      <Route path="*" element={<Navigate to={hasToken ? '/workspaces' : '/auth/signin'} replace />} />
    </Routes>
  )
}

export default AppRoutes
