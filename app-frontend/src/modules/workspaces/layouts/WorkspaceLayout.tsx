import { useMemo, useState } from 'react'
import { NavLink, Outlet } from 'react-router-dom'
import ThemeToggle from '../../../ui/components/ThemeToggle'
import { useWorkspaceAccess } from '../hooks/useWorkspaceAccess'

const WorkspaceLayout = () => {
  const { workspace, loading, error, signOut, switchWorkspace } = useWorkspaceAccess()
  const [menuOpen, setMenuOpen] = useState(false)

  const initial = useMemo(() => {
    if (!workspace?.workspaceName) return 'W'
    return workspace.workspaceName.charAt(0).toUpperCase()
  }, [workspace?.workspaceName])

  const navItems = useMemo(
    () => [
      { to: `/${workspace?.workspaceSlug || ''}`, label: 'Dashboard' },
      { to: `/${workspace?.workspaceSlug || ''}/users`, label: 'Users' },
    ],
    [workspace?.workspaceSlug],
  )

  const toggleMenu = () => setMenuOpen((open) => !open)
  const closeMenu = () => setMenuOpen(false)

  if (loading) {
    return (
      <div className="workspace-shell">
        <div className="workspace-main">
          <div className="workspace-topbar ghost">
            <div className="helper">Loading workspace...</div>
          </div>
        </div>
      </div>
    )
  }

  if (!workspace || error) {
    return (
      <div className="app-shell">
        <div className="auth-card">
          <h2 className="card-title">Workspace not available</h2>
          <p className="card-subtitle">{error || 'Could not load this workspace.'}</p>
          <div className="actions" style={{ marginTop: '12px' }}>
            <button className="button ghost" type="button" onClick={switchWorkspace}>
              Back to workspaces
            </button>
            <button className="button primary" type="button" onClick={signOut}>
              Sign out
            </button>
          </div>
        </div>
      </div>
    )
  }

  return (
    <div className="workspace-shell">
      <aside className="workspace-sidebar">
        <div className="workspace-brand">
          <div className="workspace-logo">{initial}</div>
          <div>
            <div className="workspace-name">{workspace.workspaceName}</div>
            <div className="helper">/{workspace.workspaceSlug}</div>
          </div>
        </div>
        <nav className="workspace-nav">
          {navItems.map((item) => (
            <NavLink
              key={item.to}
              to={item.to}
              className={({ isActive }) => `workspace-nav-item ${isActive ? 'active' : ''}`}
            >
              {item.label}
            </NavLink>
          ))}
        </nav>
      </aside>

      <div className="workspace-main">
        <header className="workspace-topbar">
          <div className="workspace-topbar-left">
            <div className="workspace-crumb">
              <span className="helper">Workspace</span>
              <strong>{workspace.workspaceName}</strong>
            </div>
          </div>
          <div className="workspace-topbar-actions">
            <ThemeToggle />
            <div className="user-menu" onBlur={closeMenu} tabIndex={-1}>
              <button className="user-menu-button" type="button" onClick={toggleMenu}>
                <span className="avatar">{initial}</span>
                <span className="chevron">▾</span>
              </button>
              {menuOpen ? (
                <div className="user-menu-dropdown">
                  <button type="button" onClick={() => { closeMenu(); switchWorkspace() }}>
                    Switch workspace
                  </button>
                  <button type="button" onClick={() => { closeMenu(); signOut() }}>
                    Sign out
                  </button>
                </div>
              ) : null}
            </div>
          </div>
        </header>

        <main className="workspace-content">
          <Outlet context={{ workspace }} />
        </main>
      </div>
    </div>
  )
}

export default WorkspaceLayout
