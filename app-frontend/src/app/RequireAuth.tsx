import { ReactNode } from 'react'
import { Navigate, useLocation } from 'react-router-dom'
import { authState } from '../state/auth'

type Props = {
  children: ReactNode
}

const RequireAuth = ({ children }: Props) => {
  const token = authState.getToken()
  const location = useLocation()

  if (!token) {
    return <Navigate to="/auth/signin" replace state={{ from: location }} />
  }

  return <>{children}</>
}

export default RequireAuth
