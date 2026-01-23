import { Route } from 'react-router-dom'
import InviteMemberPage from './InviteMemberPage'
import UsersPage from './UsersPage'

export const userRoutes = (
  <Route path="users">
    <Route index element={<UsersPage />} />
    <Route path="invite" element={<InviteMemberPage />} />
  </Route>
)
