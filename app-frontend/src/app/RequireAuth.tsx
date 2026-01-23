import { ReactNode } from 'react'
import { Navigate, Outlet, useLocation } from 'react-router-dom'
import { AUTH_ROUTES } from '@consts/routePaths'
import { authState } from '@state/auth'

type Props = {
  children?: ReactNode
}

const RequireAuth = ({ children }: Props) => {
  const token = authState.getToken()
  const location = useLocation()

  if (!token) {
    return <Navigate to={AUTH_ROUTES.signIn} replace state={{ from: location }} />
  }

  if (children) {
    return <>{children}</>
  }

  return <Outlet />
}

export default RequireAuth
