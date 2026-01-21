import { useEffect, useState } from 'react'
import { useNavigate, useParams } from 'react-router-dom'
import ThemeToggle from '../../../ui/components/ThemeToggle'
import { workspaceApi, WorkspaceMembership } from '../api'
import { workspaceState } from '../../../state/workspace'
import { authState } from '../../../state/auth'

const WorkspaceHomePage = () => {
  const { workspaceSlug = '' } = useParams()
  const navigate = useNavigate()
  const cached = workspaceState.get()
  const [workspace, setWorkspace] = useState<WorkspaceMembership | null>(() => {
    if (cached && cached.slug === workspaceSlug) {
      return {
        workspaceId: cached.id,
        workspaceSlug: cached.slug,
        workspaceName: cached.name,
        role: cached.role || 'member',
      }
    }
    return null
  })
  const [status, setStatus] = useState<{ loading: boolean; error: string }>({
    loading: true,
    error: '',
  })

  useEffect(() => {
    workspaceApi
      .list()
      .then((list) => {
        const match = list.find((item) => item.workspaceSlug === workspaceSlug)
        if (!match) {
          workspaceState.clear()
          navigate('/workspaces', { replace: true })
          return
        }
        workspaceState.set({
          id: match.workspaceId,
          slug: match.workspaceSlug,
          name: match.workspaceName,
          role: match.role,
        })
        setWorkspace(match)
        setStatus({ loading: false, error: '' })
      })
      .catch((err: unknown) => {
        const message = err instanceof Error ? err.message : 'Failed to load workspace'
        const statusCode = (err as { status?: number }).status
        if (statusCode === 401) {
          authState.clear()
          workspaceState.clear()
          navigate('/auth/signin', { replace: true })
          return
        }
        setStatus({ loading: false, error: message })
      })
  }, [workspaceSlug, navigate])

  const handleSwitch = () => navigate('/workspaces')

  const handleSignOut = () => {
    authState.clear()
    workspaceState.clear()
    navigate('/auth/signin', { replace: true })
  }

  return (
    <div className="app-shell">
      <div className="theme-toggle-floating">
        <ThemeToggle />
      </div>
      <div className="auth-card">
        <div className="card-header">
          <div>
            <div className="pill">Workspace</div>
            <h1 className="card-title">
              {workspace?.workspaceName || 'Loading workspace...'}
            </h1>
            <p className="card-subtitle">
              /{workspaceSlug} — You can switch workspaces or manage invites from here.
            </p>
          </div>
          <div className="meta">
            <button className="button ghost" type="button" onClick={handleSwitch}>
              Switch workspace
            </button>
            <button className="button ghost" type="button" onClick={handleSignOut}>
              Sign out
            </button>
          </div>
        </div>

        <div className="meta">
          <span className="badge">Role: {workspace?.role || 'loading'}</span>
          <span className="badge">Slug: {workspaceSlug}</span>
        </div>

        <div className="subtle-card" style={{ marginTop: '12px' }}>
          You are signed in with workspace context selected client-side. Use the navigation above to
          switch workspaces or head back to the chooser. Workspace tools will appear here.
        </div>

        {status.loading ? <div className="helper">Validating workspace access...</div> : null}
        {status.error ? <div className="helper" style={{ color: '#ef4444' }}>{status.error}</div> : null}
      </div>
    </div>
  )
}

export default WorkspaceHomePage
