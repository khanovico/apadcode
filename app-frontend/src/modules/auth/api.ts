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

export const authApi = {
  signup: (payload: SignupPayload) => apiClient.post(API_PATHS.AUTH_SIGNUP, payload),
  acceptInvite: (payload: AcceptInvitePayload) => apiClient.post(API_PATHS.AUTH_ACCEPT_INVITE, payload),
}
