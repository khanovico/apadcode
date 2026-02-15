import { useEffect, useState } from 'react'
import { NavLink, useLocation } from 'react-router-dom'
import { WorkspaceMembership } from '@modules/workspaces/api'
import { useWorkspaceContext } from '@modules/workspaces/context/WorkspaceContext'
import { WorkspaceNavItem } from '../nav'

type Props = {
  workspace: WorkspaceMembership | null
  navItems: WorkspaceNavItem[]
  isOpen?: boolean
  onNavigate?: () => void
}

const WorkspaceSidebar = ({ workspace: workspaceProp, navItems, isOpen = false, onNavigate }: Props) => {
  const location = useLocation()
  const { workspace: contextWorkspace, refreshWorkspace } = useWorkspaceContext()
  const workspace = contextWorkspace || workspaceProp
  const initial = workspace?.workspaceName ? workspace.workspaceName.charAt(0).toUpperCase() : 'W'
  const [openMap, setOpenMap] = useState<Record<string, boolean>>({})
  const [logoLoadFailed, setLogoLoadFailed] = useState(false)
  const isActive = (to: string, exact?: boolean) => {
    if (exact) {
      return location.pathname === to
    }
    return location.pathname.startsWith(to)
  }

  const renderItem = (item: WorkspaceNavItem) => {
    const active = isActive(item.to, item.exact)
    const hasChildren = !!item.children?.length
    const isOpen = hasChildren ? openMap[item.to] ?? active : false
    return (
      <div key={item.to} className="workspace-nav-group">
        <NavLink
          to={item.to}
          end={item.exact}
          className={`workspace-nav-item parent ${active ? 'active' : ''}`}
          onClick={(e) => {
            if (hasChildren) {
              e.preventDefault()
              setOpenMap((prev) => ({
                [item.to]: !isOpen,
              }))
            } else if (onNavigate) {
              onNavigate()
            }
          }}
        >
          <span className="workspace-nav-label">{item.label}</span>
          {hasChildren ? <span className={`chevron ${isOpen ? 'open' : ''}`}>▸</span> : null}
        </NavLink>
        {hasChildren ? (
          <div className={`workspace-nav-children ${isOpen ? 'open' : 'closed'}`}>
            {item.children!.map((child) => {
              const childActive = isActive(child.to, child.exact)
              return (
                <NavLink
                  key={child.to}
                  to={child.to}
                  end={child.exact}
                  className={`workspace-nav-item child ${childActive ? 'active' : ''}`}
                  onClick={() => {
                    if (onNavigate) onNavigate()
                  }}
                >
                  <span>{child.label}</span>
                </NavLink>
              )
            })}
          </div>
        ) : null}
      </div>
    )
  }

  useEffect(() => {
    const next: Record<string, boolean> = {}
    navItems.forEach((item) => {
      if (item.children?.length) {
        const parentActive = isActive(item.to, item.exact)
        const childActive = item.children.some((child) => isActive(child.to, child.exact))
        next[item.to] = parentActive || childActive
      }
    })
    setOpenMap(next)
  }, [location.pathname, navItems])

  useEffect(() => {
    setLogoLoadFailed(false)
  }, [workspace?.logoUrl])

  const hasLogo = !!workspace?.logoUrl && workspace.logoUrl.trim() !== '' && !logoLoadFailed

  return (
    <aside className={`workspace-sidebar ${isOpen ? 'open' : ''}`}>
      <div className="workspace-brand">
        {hasLogo ? (
          <div
            className="workspace-logo"
            style={{
              width: 36,
              height: 36,
              borderRadius: 10,
              display: 'flex',
              alignItems: 'center',
              justifyContent: 'center',
              backgroundColor: 'transparent',
            }}
          >
            <img
              src={workspace.logoUrl}
              alt={workspace.workspaceName || 'Workspace'}
              style={{
                maxWidth: '100%',
                maxHeight: '100%',
                width: 'auto',
                height: 'auto',
                borderRadius: 10,
                objectFit: 'scale-down',
                backgroundColor: 'transparent',
                display: 'block',
              }}
              onError={() => {
                setLogoLoadFailed(true)
                void refreshWorkspace()
              }}
            />
          </div>
        ) : (
          <div className="workspace-logo">{initial}</div>
        )}
        <div>
          <div className="workspace-name">{workspace?.workspaceName || 'Workspace'}</div>
          <div className="helper">/{workspace?.workspaceSlug || 'loading'}</div>
        </div>
      </div>
      <nav className="workspace-nav">
        {navItems.map(renderItem)}
      </nav>
    </aside>
  )
}

export default WorkspaceSidebar
