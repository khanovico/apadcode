import { authState } from '@state/auth'

type WorkspacePerm = { wid: string; perms: string[] }
type DecodedPayload = {
  perms?: string[]
  permissions?: string[]
  wps?: WorkspacePerm[]
}

const decodeBase64Url = (value: string): string | null => {
  const normalized = value.replace(/-/g, '+').replace(/_/g, '/')
  const padding = normalized.length % 4
  const padded = padding ? `${normalized}${'='.repeat(4 - padding)}` : normalized
  try {
    return atob(padded)
  } catch {
    return null
  }
}

const decodePayload = (token: string): DecodedPayload | null => {
  if (!token) return null
  const parts = token.split('.')
  if (parts.length < 2) return null
  try {
    const json = decodeBase64Url(parts[1])
    if (!json) return null
    return JSON.parse(json)
  } catch {
    return null
  }
}

export const getPermissions = (workspaceId?: string): string[] => {
  const token = authState.getToken()
  const payload = decodePayload(token)
  if (!payload) return []
  if (workspaceId && payload.wps) {
    const match = payload.wps.find((w) => w.wid === workspaceId)
    if (match) return match.perms || []
  }
  return payload.perms || payload.permissions || []
}

export const hasPermission = (perm: string, workspaceId?: string) => {
  const perms = getPermissions(workspaceId)
  return perms.includes(perm)
}
