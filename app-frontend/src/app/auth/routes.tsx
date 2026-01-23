import { Navigate, Route } from 'react-router-dom'
import { AUTH_ROUTE_SEGMENTS, AUTH_ROUTES, APP_ROUTE_PATHS } from '@consts/routePaths'
import AcceptInvitePage from '@modules/auth/pages/AcceptInvitePage'
import SignInPage from '@modules/auth/pages/SignInPage'
import SignUpPage from '@modules/auth/pages/SignUpPage'

export const authRoutes = (
  <Route path={APP_ROUTE_PATHS.auth}>
    <Route index element={<Navigate to={AUTH_ROUTES.signIn} replace />} />
    <Route path={AUTH_ROUTE_SEGMENTS.signIn} element={<SignInPage />} />
    <Route path={AUTH_ROUTE_SEGMENTS.signUp} element={<SignUpPage />} />
    <Route path={AUTH_ROUTE_SEGMENTS.acceptInvite} element={<AcceptInvitePage />} />
    <Route path="*" element={<Navigate to={AUTH_ROUTES.signIn} replace />} />
  </Route>
)
