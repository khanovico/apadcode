import { Link, useNavigate } from 'react-router-dom'
import { useEffect, useRef, useState } from 'react'
import { WorkspaceMembership } from '@modules/workspaces/api'
import { useWorkspaceContext } from '@modules/workspaces/context/WorkspaceContext'
import { PERMISSIONS } from '@consts/permissions'
import { hasPermission } from '@modules/workspaces/permissions'
import { WORKSPACE_ROUTES } from '@consts/routePaths'
import ThemeToggle from '@ui/components/ThemeToggle'

type Props = {
  breadcrumb: { label: string; to: string }[]
  workspace: WorkspaceMembership | null
  onToggleSidebar: () => void
  onSwitchWorkspace: () => void
  onSignOut: () => void
}

const WorkspaceTopbar = ({ breadcrumb, workspace, onToggleSidebar, onSwitchWorkspace, onSignOut }: Props) => {
  const [menuOpen, setMenuOpen] = useState(false)
  const menuRef = useRef<HTMLDivElement | null>(null)
  const navigate = useNavigate()
  const { user, refreshUser } = useWorkspaceContext()
  const initial = user?.name ? user.name.charAt(0).toUpperCase() : 'U'
  const canManageWorkspace = workspace ? hasPermission(workspace.role, PERMISSIONS.WORKSPACE_MANAGE) : false

  useEffect(() => {
    refreshUser()
  }, [refreshUser])

  const toggleMenu = () => setMenuOpen((open) => !open)
  const closeMenu = () => setMenuOpen(false)

  const handleSwitch = () => {
    closeMenu()
    onSwitchWorkspace()
  }

  const handleSignOut = () => {
    closeMenu()
    onSignOut()
  }

  const handleWorkspaceSettings = () => {
    closeMenu()
    if (workspace) {
      navigate(`${WORKSPACE_ROUTES.settings(workspace.workspaceId)}#workspace`)
    }
  }

  const handleUserSettings = () => {
    closeMenu()
    if (workspace) {
      navigate(`${WORKSPACE_ROUTES.settings(workspace.workspaceId)}#user`)
    }
  }

  useEffect(() => {
    if (!menuOpen) return
    const handleClick = (e: MouseEvent) => {
      if (menuRef.current && e.target instanceof Node && menuRef.current.contains(e.target)) return
      closeMenu()
    }
    document.addEventListener('mousedown', handleClick)
    return () => document.removeEventListener('mousedown', handleClick)
  }, [menuOpen])

  return (
    <header className="workspace-topbar">
      <div className="workspace-topbar-left">
        <button className="workspace-menu-button" type="button" onClick={onToggleSidebar} aria-label="Toggle navigation">
          ☰
        </button>
        <nav className="workspace-breadcrumb">
          {breadcrumb.map((item, idx) => (
            <span key={item.to} className="crumb">
              {idx > 0 ? <span className="crumb-sep">/</span> : null}
              <Link to={item.to}>{item.label}</Link>
            </span>
          ))}
        </nav>
      </div>
      <div className="workspace-topbar-actions">
        <ThemeToggle />
        <div className="user-menu" ref={menuRef}>
          <button type="button" onClick={toggleMenu} className="user-menu-button">
            {user?.avatarUrl ? (
              <div
                className="avatar"
                style={{
                  width: 28,
                  height: 28,
                  borderRadius: '50%',
                  display: 'flex',
                  alignItems: 'center',
                  justifyContent: 'center',
                  backgroundColor: 'transparent',
                }}
              >
                <img
                  src={user.avatarUrl}
                  alt={user.name || 'User'}
                  style={{
                    maxWidth: '100%',
                    maxHeight: '100%',
                    width: 'auto',
                    height: 'auto',
                    borderRadius: '50%',
                    objectFit: 'scale-down',
                    backgroundColor: 'transparent',
                    display: 'block',
                  }}
                />
              </div>
            ) : (
              <span className="avatar">{initial}</span>
            )}
            {user?.name && <span className="user-menu-name">{user.name}</span>}
            <span className="chevron">▾</span>
          </button>
          {menuOpen ? (
            <div className="user-menu-dropdown">
              {canManageWorkspace ? (
                <button type="button" className="user-menu-item" onClick={handleWorkspaceSettings}>
                  Workspace settings
                </button>
              ) : null}
              <button type="button" className="user-menu-item" onClick={handleUserSettings}>
                User settings
              </button>
              <div className="user-menu-divider" />
              <button type="button" className="user-menu-item" onClick={handleSwitch}>
                Switch workspace
              </button>
              <button type="button" className="user-menu-item" onClick={handleSignOut}>
                Sign out
              </button>
            </div>
          ) : null}
        </div>
      </div>
    </header>
  )
}

export default WorkspaceTopbar
