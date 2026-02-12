export const API_PATHS = {
  AUTH: '/auth',
  AUTH_SIGNUP: '/auth/signup',
  AUTH_SIGNUP_VERIFICATION_CODE: '/auth/signup/verification-code',
  AUTH_ACCEPT_INVITE: '/auth/accept-invite',
  AUTH_SIGNIN: '/auth/login',
  AUTH_ME: '/auth/me',
  WORKSPACES: '/workspaces',
} as const

export type ApiPathKey = keyof typeof API_PATHS
