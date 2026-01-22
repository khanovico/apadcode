import { useState } from 'react'
import ThemeToggle from '../../../ui/components/ThemeToggle'
import Button from '../../../ui/components/Button'
import { WorkspaceMembership } from '../api'

type Props = {
  activeLabel: string
  workspace: WorkspaceMembership | null
  onToggleSidebar: () => void
  onSwitchWorkspace: () => void
  onSignOut: () => void
}

const WorkspaceTopbar = ({ activeLabel, workspace, onToggleSidebar, onSwitchWorkspace, onSignOut }: Props) => {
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
        <div className="workspace-crumb">
          <span className="helper">{activeLabel}</span>
          <strong>{workspace?.workspaceName || 'Loading...'}</strong>
        </div>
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
