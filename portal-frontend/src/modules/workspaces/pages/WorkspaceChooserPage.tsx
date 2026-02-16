import { ChangeEvent, FormEvent, useEffect, useState } from 'react'
import { useLocation, useNavigate } from 'react-router-dom'
import { AUTH_ROUTES } from '@consts/routePaths'
import { authState } from '@state/auth'
import { workspaceState } from '@state/workspace'
import { WorkspaceMembership, workspaceApi } from '@modules/workspaces/api'
import FormField from '@ui/components/FormField'
import LoadingState from '@ui/components/LoadingState'
import ThemeToggle from '@ui/components/ThemeToggle'

const WorkspaceChooserPage = () => {
  const location = useLocation()
  const initialMemberships =
    ((location.state as { memberships?: WorkspaceMembership[] } | null)?.memberships) || []
  const [memberships, setMemberships] = useState<WorkspaceMembership[]>(initialMemberships)
  const [loading, setLoading] = useState(initialMemberships.length === 0)
  const [error, setError] = useState('')
  const [createName, setCreateName] = useState('')
  const [creating, setCreating] = useState(false)
  const navigate = useNavigate()

  useEffect(() => {
    let cancelled = false
    workspaceApi
      .list()
      .then((res) => {
        if (cancelled) return
        setMemberships(res)
        setLoading(false)
      })
      .catch((err: unknown) => {
        if (cancelled) return
        const message = err instanceof Error ? err.message : 'Failed to load workspaces'
        const status = (err as { status?: number }).status
        if (status === 401) {
          authState.clear()
          workspaceState.clear()
          navigate(AUTH_ROUTES.signIn, { replace: true })
          return
        }
        setError(message)
        setLoading(false)
      })
    return () => {
      cancelled = true
    }
  }, [navigate])

  const handleSelect = (membership: WorkspaceMembership) => {
    workspaceState.set({
      id: membership.workspaceId,
      slug: membership.workspaceSlug,
      name: membership.workspaceName,
      role: membership.role,
      logoUrl: membership.logoUrl || '',
    })
    navigate(`/${membership.workspaceId}`)
  }

  const handleCreate = (e: FormEvent<HTMLFormElement>) => {
    e.preventDefault()
    const trimmedName = createName.trim()
    if (!trimmedName) {
      setError('Workspace name is required')
      return
    }
    setCreating(true)
    setError('')
    workspaceApi
      .create({ name: trimmedName })
      .then((res) => {
        workspaceState.set({
          id: res.workspace.id,
          slug: res.workspace.slug,
          name: res.workspace.name,
          role: res.role,
          logoUrl: res.workspace.logoUrl || '',
        })
        navigate(`/${res.workspace.id}`)
      })
      .catch((err: unknown) => {
        const message = err instanceof Error ? err.message : 'Failed to create workspace'
        setError(message)
      })
      .finally(() => setCreating(false))
  }

  const updateName = (e: ChangeEvent<HTMLInputElement>) => setCreateName(e.target.value)

  const handleSignOut = () => {
    authState.clear()
    workspaceState.clear()
    navigate(AUTH_ROUTES.signIn, { replace: true })
  }

  return (
    <div className="app-shell">
      <div className="theme-toggle-floating">
        <ThemeToggle />
      </div>
      <div className="auth-card">
        <div className="card-header">
          <div>
            <div className="pill">Workspace access</div>
            <h1 className="card-title">Choose Workspace</h1>
          </div>
          <button className="button ghost" type="button" onClick={handleSignOut}>
            Sign out
          </button>
        </div>

        <section>
          <div className="eyebrow">Your workspaces</div>
          {loading ? <LoadingState message="Loading your workspaces..." count={3} /> : null}
          {!loading && memberships.length === 0 ? (
            <div className="subtle-card">
              No workspaces yet. Create one below or accept an invite sent to your email.
            </div>
          ) : null}
          <div className="workspace-grid">
            {memberships.map((membership) => (
              <div key={membership.workspaceId} className="workspace-card">
                <div className="meta">
                  <span className="badge">{membership.role}</span>
                  <span className="helper">/{membership.workspaceSlug}</span>
                </div>
                <h3>{membership.workspaceName}</h3>
                <p className="helper">Owner or admin can manage invites and billing.</p>
                <div className="workspace-actions">
                  <button
                    className="button primary"
                    type="button"
                    onClick={() => handleSelect(membership)}
                  >
                    Enter workspace
                  </button>
                </div>
              </div>
            ))}
          </div>
        </section>

        <section style={{ marginTop: '18px' }}>
          <div className="eyebrow">Start a new workspace</div>
          <form className="form-stack" onSubmit={handleCreate}>
            <FormField
              label="Workspace name"
              name="workspaceName"
              value={createName}
              onChange={updateName}
              placeholder="Product Design"
            />
            <div className="actions">
              <div className="helper"></div>
              <button className="button primary" type="submit" disabled={creating}>
                {creating ? 'Creating...' : 'Create workspace'}
              </button>
            </div>
          </form>
        </section>

        {error ? <div className="helper" style={{ color: '#ef4444' }}>{error}</div> : null}
      </div>
    </div>
  )
}

export default WorkspaceChooserPage
