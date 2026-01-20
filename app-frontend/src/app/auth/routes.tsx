import { Navigate, Route } from 'react-router-dom'
import SignInPage from '../../modules/auth/pages/SignInPage'
import SignUpPage from '../../modules/auth/pages/SignUpPage'
import AcceptInvitePage from '../../modules/auth/pages/AcceptInvitePage'

export const authRoutes = (
  <Route path="/auth">
    <Route index element={<Navigate to="/auth/signin" replace />} />
    <Route path="signin" element={<SignInPage />} />
    <Route path="signup" element={<SignUpPage />} />
    <Route path="accept-invite" element={<AcceptInvitePage />} />
    <Route path="*" element={<Navigate to="/auth/signin" replace />} />
  </Route>
)
