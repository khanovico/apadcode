import { Link } from 'react-router-dom'
import { useEffect, useRef, useState } from 'react'
import { WorkspaceMembership } from '@modules/workspaces/api'
import { useWorkspaceContext } from '@modules/workspaces/context/WorkspaceContext'
import ThemeToggle from '@ui/components/ThemeToggle'
import Button from '@ui/components/Button'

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
  const { user, refreshUser } = useWorkspaceContext()
  const initial = user?.name ? user.name.charAt(0).toUpperCase() : 'U'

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
          <Button variant="ghost" type="button" onClick={toggleMenu} className="user-menu-button">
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
            <span className="chevron">▾</span>
          </Button>
          {menuOpen ? (
            <div className="user-menu-dropdown">
              <Button variant="ghost" type="button" onClick={handleSwitch}>
                Switch workspace
              </Button>
              <Button variant="ghost" type="button" onClick={handleSignOut}>
                Sign out
              </Button>
            </div>
          ) : null}
        </div>
      </div>
    </header>
  )
}

export default WorkspaceTopbar
