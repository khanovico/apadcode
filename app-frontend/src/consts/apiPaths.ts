export const API_PATHS = {
  AUTH_SIGNUP: '/auth/signup',
  AUTH_ACCEPT_INVITE: '/auth/accept-invite',
  AUTH_SIGNIN: '/auth/login',
  WORKSPACES: '/workspaces',
} as const

export type ApiPathKey = keyof typeof API_PATHS
