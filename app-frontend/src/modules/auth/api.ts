import { apiClient } from '../../lib/apiClient'
import { API_PATHS } from '../../consts/apiPaths'

export type SignupPayload = {
  name: string
  email: string
  workspaceName: string
  password: string
}

export type AcceptInvitePayload = {
  token: string
  name: string
  password: string
}

export type SignInPayload = {
  email: string
  password: string
  workspaceId: string
}

export type AuthResponse = {
  token?: string
  user?: unknown
  workspaceId?: string
  role?: string
}

export const authApi = {
  signup: (payload: SignupPayload) => apiClient.post<AuthResponse>(API_PATHS.AUTH_SIGNUP, payload),
  acceptInvite: (payload: AcceptInvitePayload) =>
    apiClient.post<AuthResponse>(API_PATHS.AUTH_ACCEPT_INVITE, payload),
  signin: (payload: SignInPayload) => apiClient.post<AuthResponse>(API_PATHS.AUTH_SIGNIN, payload),
}
