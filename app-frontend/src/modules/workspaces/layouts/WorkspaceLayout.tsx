import { useMemo } from 'react'
import { Outlet, useLocation } from 'react-router-dom'
import { useWorkspaceAccess } from '../hooks/useWorkspaceAccess'
import WorkspaceSidebar from '../components/WorkspaceSidebar'
import WorkspaceTopbar from '../components/WorkspaceTopbar'
import { buildWorkspaceNav } from '../nav'

const WorkspaceLayout = () => {
  const { workspace, loading, error, signOut, switchWorkspace } = useWorkspaceAccess()
  const location = useLocation()
  const navItems = useMemo(() => buildWorkspaceNav(workspace?.workspaceSlug || ''), [workspace?.workspaceSlug])

  const activeLabel = useMemo(() => {
    const match = navItems.find((item) => location.pathname.startsWith(item.to))
    return match?.label || 'Workspace'
  }, [location.pathname, navItems])

  return (
    <div className="workspace-shell">
      <WorkspaceSidebar workspace={workspace} navItems={navItems} />

      <div className="workspace-main">
        <WorkspaceTopbar
          activeLabel={activeLabel}
          workspace={workspace}
          onSwitchWorkspace={switchWorkspace}
          onSignOut={signOut}
        />

        <main className="workspace-content">
          {!workspace || loading ? (
            <div className="panel subtle-card">
              {error ? (
                <>
                  <div className="eyebrow">Error</div>
                  <p className="helper">{error}</p>
                  <div className="actions" style={{ marginTop: '10px' }}>
                    <button className="button ghost" type="button" onClick={switchWorkspace}>
                      Back to workspaces
                    </button>
                    <button className="button primary" type="button" onClick={signOut}>
                      Sign out
                    </button>
                  </div>
                </>
              ) : (
                <div className="helper">Loading workspace...</div>
              )}
            </div>
          ) : (
            <Outlet context={{ workspace }} />
          )}
        </main>
      </div>
    </div>
  )
}

export default WorkspaceLayout
