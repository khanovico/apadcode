import { createContext, useContext, useCallback, useState, useEffect, ReactNode } from 'react'
import { WorkspaceMembership, workspaceApi } from '@modules/workspaces/api'
import { authApi, User } from '@modules/auth/api'
import { workspaceState } from '@state/workspace'

type WorkspaceContextValue = {
  workspace: WorkspaceMembership | null
  user: User | null
  refreshWorkspace: () => Promise<void>
  refreshUser: () => Promise<void>
}

const WorkspaceContext = createContext<WorkspaceContextValue | undefined>(undefined)

export const useWorkspaceContext = () => {
  const context = useContext(WorkspaceContext)
  if (!context) {
    throw new Error('useWorkspaceContext must be used within WorkspaceContextProvider')
  }
  return context
}

type Props = {
  children: ReactNode
  initialWorkspace: WorkspaceMembership | null
  workspaceSlug: string
}

export const WorkspaceContextProvider = ({ children, initialWorkspace, workspaceSlug }: Props) => {
  const [workspace, setWorkspace] = useState<WorkspaceMembership | null>(initialWorkspace)
  const [user, setUser] = useState<User | null>(null)

  const refreshWorkspace = useCallback(async () => {
    try {
      const list = await workspaceApi.list()
      const match = list.find((item) => item.workspaceSlug === workspaceSlug)
      if (match) {
        workspaceState.set({
          id: match.workspaceId,
          slug: match.workspaceSlug,
          name: match.workspaceName,
          role: match.role,
          logoUrl: match.logoUrl || '',
        })
        setWorkspace(match)
      }
    } catch {
      // Ignore errors
    }
  }, [workspaceSlug])

  const refreshUser = useCallback(async () => {
    try {
      const res = await authApi.me()
      if (res.user) {
        setUser(res.user)
      }
    } catch {
      // Ignore errors
    }
  }, [])

  useEffect(() => {
    setWorkspace(initialWorkspace)
  }, [initialWorkspace])

  return (
    <WorkspaceContext.Provider value={{ workspace, user, refreshWorkspace, refreshUser }}>
      {children}
    </WorkspaceContext.Provider>
  )
}

