import { API_PATHS } from '@consts/apiPaths'
import { apiClient } from '@lib/apiClient'
import { WorkspaceMembership } from '@modules/workspaces/api'

export type User = {
  id: string
  email: string
  name: string
  avatarUrl?: string
  status?: string
}

export type WorkspaceSummary = {
  id: string
  name: string
  slug: string
  ownerId?: string
  createdAt?: string
  updatedAt?: string
}

export type SignupPayload = {
  name: string
  email: string
  password: string
  verificationCode: string
}

export type SignupVerificationCodePayload = {
  email: string
}

export type SignupVerificationCodeResponse = {
  message: string
  expiresInSeconds: number
  codeLength: number
}

export type AcceptInvitePayload = {
  token: string
  name: string
  password: string
}

export type SignInPayload = {
  email: string
  password: string
}

export type AuthResponse = {
  token?: string
  user?: User
  workspace?: WorkspaceSummary
  role?: string
  memberships?: WorkspaceMembership[]
}

export const authApi = {
  sendSignupVerificationCode: (payload: SignupVerificationCodePayload) =>
    apiClient.post<SignupVerificationCodeResponse>(API_PATHS.AUTH_SIGNUP_VERIFICATION_CODE, payload),
  signup: (payload: SignupPayload) => apiClient.post<AuthResponse>(API_PATHS.AUTH_SIGNUP, payload),
  acceptInvite: (payload: AcceptInvitePayload) =>
    apiClient.post<AuthResponse>(API_PATHS.AUTH_ACCEPT_INVITE, payload),
  signin: (payload: SignInPayload) => apiClient.post<AuthResponse>(API_PATHS.AUTH_SIGNIN, payload),
  me: () => apiClient.get<{ user: User }>(API_PATHS.AUTH_ME),
}
