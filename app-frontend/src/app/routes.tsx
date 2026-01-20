import { Navigate, Route, Routes } from 'react-router-dom'
import { authRoutes } from './auth/routes'

const AppRoutes = () => {
  return (
    <Routes>
      <Route index element={<Navigate to="/auth/signin" replace />} />
      {authRoutes}
      <Route path="/" element={<Navigate to="/auth/signin" replace />} />
      <Route path="*" element={<Navigate to="/auth/signin" replace />} />
    </Routes>
  )
}

export default AppRoutes
