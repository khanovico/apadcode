import { useState } from 'react'
import ThemeToggle from '@ui/components/ThemeToggle'
import Button from '@ui/components/Button'
import { WorkspaceMembership } from '../api'
import { Link } from 'react-router-dom'

type Props = {
  breadcrumb: { label: string; to: string }[]
  workspace: WorkspaceMembership | null
  onToggleSidebar: () => void
  onSwitchWorkspace: () => void
  onSignOut: () => void
}

const WorkspaceTopbar = ({ breadcrumb, workspace, onToggleSidebar, onSwitchWorkspace, onSignOut }: Props) => {
  const [menuOpen, setMenuOpen] = useState(false)
  const initial = workspace?.workspaceName ? workspace.workspaceName.charAt(0).toUpperCase() : 'W'

  const toggleMenu = () => setMenuOpen((open) => !open)
  const closeMenu = () => setMenuOpen(false)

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
        <div className="user-menu" onBlur={closeMenu} tabIndex={-1}>
          <Button variant="ghost" type="button" onClick={toggleMenu} className="user-menu-button">
            <span className="avatar">{initial}</span>
            <span className="chevron">▾</span>
          </Button>
          {menuOpen ? (
            <div className="user-menu-dropdown">
              <Button variant="ghost" type="button" onClick={() => { closeMenu(); onSwitchWorkspace() }}>
                Switch workspace
              </Button>
              <Button variant="ghost" type="button" onClick={() => { closeMenu(); onSignOut() }}>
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
