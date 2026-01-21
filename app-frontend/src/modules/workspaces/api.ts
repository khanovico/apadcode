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

export const workspaceApi = {
  list: () => apiClient.get<WorkspaceMembership[]>(API_PATHS.WORKSPACES),
  create: (payload: { name: string }) => apiClient.post<CreateWorkspaceResponse>(API_PATHS.WORKSPACES, payload),
}
