import { API_PATHS } from '../../consts/apiPaths'
import { apiClient } from '../../lib/apiClient'

export type Workspace = {
  id: string
  name: string
  slug: string
  ownerId?: string
  createdAt?: string
  updatedAt?: string
}

export type WorkspaceMembership = {
  workspaceId: string
  workspaceName: string
  workspaceSlug: string
  role: string
}

export type CreateWorkspaceResponse = {
  workspace: Workspace
  role: string
}

export type WorkspaceMember = {
  id: string
  workspaceId: string
  userId: string
  name: string
  email: string
  status: string
  role: string
  joinedAt: number
}

export type PaginatedMembers = {
  items: WorkspaceMember[]
  page: number
  pageSize: number
  total: number
  totalPages: number
}

export const workspaceApi = {
  list: () => apiClient.get<WorkspaceMembership[]>(API_PATHS.WORKSPACES),
  create: (payload: { name: string }) => apiClient.post<CreateWorkspaceResponse>(API_PATHS.WORKSPACES, payload),
  members: (
    workspaceId: string,
    page = 1,
    pageSize = 10,
    options?: { search?: string; roles?: string[]; statuses?: string[]; sortBy?: string; sortDir?: 'asc' | 'desc' },
  ) => {
    const params = new URLSearchParams()
    params.set('page', String(page))
    params.set('pageSize', String(pageSize))
    if (options?.search) params.set('q', options.search)
    if (options?.roles?.length) params.set('roles', options.roles.join(','))
    if (options?.statuses?.length) params.set('statuses', options.statuses.join(','))
    if (options?.sortBy) params.set('sort', options.sortBy)
    if (options?.sortDir) params.set('dir', options.sortDir)

    return apiClient.get<PaginatedMembers>(`${API_PATHS.WORKSPACES}/${workspaceId}/members?${params.toString()}`)
  },
  inviteMember: (workspaceId: string, payload: { email: string; role: string; expiresInHours: number }) =>
    apiClient.post(`${API_PATHS.WORKSPACES}/${workspaceId}/invites`, payload),
}
