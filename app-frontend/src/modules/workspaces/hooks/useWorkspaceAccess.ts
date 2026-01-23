import { useEffect, useState } from 'react'
import { useNavigate, useParams } from 'react-router-dom'
import { APP_ROUTE_PATHS, AUTH_ROUTES } from '@consts/routePaths'
import { authState } from '@state/auth'
import { workspaceState } from '@state/workspace'
import { WorkspaceMembership, workspaceApi } from '@modules/workspaces/api'

type WorkspaceAccessState = {
  workspace: WorkspaceMembership | null
  loading: boolean
  error: string
}

export const useWorkspaceAccess = () => {
  const { workspaceSlug = '' } = useParams()
  const navigate = useNavigate()
  const cached = workspaceState.get()
  const [state, setState] = useState<WorkspaceAccessState>(() => {
    if (cached && cached.slug === workspaceSlug) {
      return {
        workspace: {
          workspaceId: cached.id,
          workspaceSlug: cached.slug,
          workspaceName: cached.name,
          role: cached.role || 'member',
        },
        loading: false,
        error: '',
      }
    }
    return { workspace: null, loading: true, error: '' }
  })

  useEffect(() => {
    let cancelled = false
    setState((prev) => {
      if (prev.workspace && prev.workspace.workspaceSlug === workspaceSlug) {
        return { ...prev, loading: false, error: '' }
      }
      return { workspace: prev.workspace, loading: true, error: '' }
    })
    workspaceApi
      .list()
      .then((list) => {
        if (cancelled) return
        const match = list.find((item) => item.workspaceSlug === workspaceSlug)
        if (!match) {
          workspaceState.clear()
          navigate(APP_ROUTE_PATHS.workspaces, { replace: true })
          return
        }
        workspaceState.set({
          id: match.workspaceId,
          slug: match.workspaceSlug,
          name: match.workspaceName,
          role: match.role,
        })
        setState({ workspace: match, loading: false, error: '' })
      })
      .catch((err: unknown) => {
        if (cancelled) return
        const message = err instanceof Error ? err.message : 'Failed to load workspace'
        const statusCode = (err as { status?: number }).status
        if (statusCode === 401) {
          authState.clear()
          workspaceState.clear()
          navigate(AUTH_ROUTES.signIn, { replace: true })
          return
        }
        setState((prev) => ({ ...prev, loading: false, error: message }))
      })

    return () => {
      cancelled = true
    }
  }, [workspaceSlug, navigate])

  const signOut = () => {
    authState.clear()
    workspaceState.clear()
    navigate(AUTH_ROUTES.signIn, { replace: true })
  }

  const switchWorkspace = () => {
    navigate(APP_ROUTE_PATHS.workspaces, { replace: true })
  }

  return { ...state, signOut, switchWorkspace }
}
