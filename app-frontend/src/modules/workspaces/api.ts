import { API_PATHS } from '@consts/apiPaths'
import { apiClient } from '@lib/apiClient'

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

export type Problem = {
  id: string
  workspaceId: string
  parentId?: string
  status: 'draft' | 'published'
  version: number
  title: string
  difficulty: string
  tags: string[]
  timeLimitMinutes: number
  description: string
  inputSpec: string
  outputSpec: string
  constraints: string
  samples: { input: string; output: string }[]
  updatedAt: number
  createdAt: number
}

export type PaginatedProblems = {
  items: Problem[]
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
  listProblems: (
    workspaceId: string,
    page = 1,
    pageSize = 20,
    options?: {
      search?: string
      tags?: string[]
      difficulty?: string[]
      statuses?: string[]
      sortBy?: string
      sortDir?: 'asc' | 'desc'
      latest?: boolean
    },
  ) => {
    const params = new URLSearchParams()
    params.set('page', String(page))
    params.set('pageSize', String(pageSize))
    if (options?.search) params.set('q', options.search)
    if (options?.tags?.length) params.set('tags', options.tags.join(','))
    if (options?.difficulty?.length) params.set('difficulty', options.difficulty.join(','))
    if (options?.statuses?.length) params.set('status', options.statuses.join(','))
    if (options?.sortBy) params.set('sort', options.sortBy)
    if (options?.sortDir) params.set('dir', options.sortDir)
    if (options?.latest) params.set('latest', '1')
    return apiClient.get<PaginatedProblems>(`${API_PATHS.WORKSPACES}/${workspaceId}/problems?${params.toString()}`)
  },
  getProblem: (workspaceId: string, id: string) =>
    apiClient.get<Problem>(`${API_PATHS.WORKSPACES}/${workspaceId}/problems/${id}`),
  publishProblem: (workspaceId: string, id: string) =>
    apiClient.put<Problem>(`${API_PATHS.WORKSPACES}/${workspaceId}/problems/${id}/publish`, {}),
  createProblemVersion: (
    workspaceId: string,
    id: string,
    payload: Partial<Problem>,
    status: 'draft' | 'published',
  ) => {
    const body = {
      title: payload.title || '',
      difficulty: payload.difficulty || 'medium',
      tags: payload.tags || [],
      timeLimitMinutes: payload.timeLimitMinutes || 60,
      description: payload.description || '',
      inputSpec: payload.inputSpec || '',
      outputSpec: payload.outputSpec || '',
      constraints: payload.constraints || '',
      samples: payload.samples || [],
    }
    const params = new URLSearchParams({ status })
    return apiClient.post<Problem>(
      `${API_PATHS.WORKSPACES}/${workspaceId}/problems/${id}/versions?${params.toString()}`,
      body,
    )
  },
  saveProblem: (workspaceId: string, payload: Partial<Problem> & { id?: string; status?: 'draft' | 'published' }) => {
    const body = {
      title: payload.title || '',
      difficulty: payload.difficulty || 'medium',
      tags: payload.tags || [],
      timeLimitMinutes: payload.timeLimitMinutes || 60,
      description: payload.description || '',
      inputSpec: payload.inputSpec || '',
      outputSpec: payload.outputSpec || '',
      constraints: payload.constraints || '',
      samples: payload.samples || [],
      ...(payload.status ? { status: payload.status } : {}),
    }
    if (payload.id) {
      return apiClient.put<Problem>(`${API_PATHS.WORKSPACES}/${workspaceId}/problems/${payload.id}`, body)
    }
    return apiClient.post<Problem>(`${API_PATHS.WORKSPACES}/${workspaceId}/problems`, body)
  },
}
