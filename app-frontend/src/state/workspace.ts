export type WorkspaceContext = {
  id: string
  slug: string
  name: string
  role?: string
  logoUrl?: string
}

const WORKSPACE_KEY = 'portal_workspace'

let cachedWorkspace: WorkspaceContext | null = null

const loadWorkspace = () => {
  if (typeof localStorage === 'undefined') return null
  try {
    const stored = localStorage.getItem(WORKSPACE_KEY)
    if (!stored) return null
    cachedWorkspace = JSON.parse(stored) as WorkspaceContext
    return cachedWorkspace
  } catch (err) {
    console.warn('Failed to load workspace from storage', err)
    return null
  }
}

const saveWorkspace = (workspace: WorkspaceContext | null) => {
  cachedWorkspace = workspace
  if (typeof localStorage === 'undefined') return
  if (workspace) {
    localStorage.setItem(WORKSPACE_KEY, JSON.stringify(workspace))
  } else {
    localStorage.removeItem(WORKSPACE_KEY)
  }
}

loadWorkspace()

export const workspaceState = {
  get: () => cachedWorkspace,
  set: (workspace: WorkspaceContext) => saveWorkspace(workspace),
  clear: () => saveWorkspace(null),
}
