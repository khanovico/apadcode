import { useEffect, useMemo, useState } from 'react'
import { Outlet, useLocation } from 'react-router-dom'
import { WORKSPACE_ROUTES } from '@consts/routePaths'
import { useWorkspaceAccess } from '../hooks/useWorkspaceAccess'
import WorkspaceSidebar from '../components/WorkspaceSidebar'
import WorkspaceTopbar from '../components/WorkspaceTopbar'
import { buildWorkspaceNav } from '../nav'

const WorkspaceLayout = () => {
  const { workspace, loading, error, signOut, switchWorkspace } = useWorkspaceAccess()
  const location = useLocation()
  const navItems = useMemo(() => buildWorkspaceNav(workspace?.workspaceSlug || ''), [workspace?.workspaceSlug])
  const [sidebarOpen, setSidebarOpen] = useState(false)

  const labelMap: Record<string, string> = {
    '/users': 'Users',
    '/users/invite': 'Invite new member',
    '/problems': 'Problems',
    '/problems/list': 'List',
    '/problems/editor': 'Editor',
    '/tests': 'Tests',
    '/results': 'Results',
    '/settings': 'Settings',
  }

  const breadcrumb = useMemo(() => {
    const parts = location.pathname.split('/').filter(Boolean)
    if (parts.length === 0) return []

    const flatNav = navItems.flatMap((item) => [item, ...(item.children ?? [])])
    const slug = parts[0]
    const base = `/${slug}`

    // root (dashboard) breadcrumb only when at base
    const crumbs: { label: string; to: string }[] = []
    if (parts.length === 1) {
      crumbs.push({ label: 'Dashboard', to: base })
      return crumbs
    }

    let accum = base
    // iterate remaining segments after slug
    parts.slice(1).forEach((part) => {
      accum = `${accum}/${part}`
      const stripSlug = accum.replace(`/${slug}`, '') || '/'
      const override = labelMap[stripSlug]
      const exact = flatNav.find((n) => n.to === accum)
      const label = override || (exact ? exact.label : decodeURIComponent(part))
      crumbs.push({ label, to: accum })
    })

    return crumbs
  }, [location.pathname, navItems])

  const closeSidebar = () => setSidebarOpen(false)

  // close mobile sidebar when navigation changes
  useEffect(() => {
    closeSidebar()
  }, [location.pathname])

  return (
    <div className={`workspace-shell ${sidebarOpen ? 'nav-open' : ''}`}>
      <WorkspaceSidebar workspace={workspace} navItems={navItems} isOpen={sidebarOpen} onNavigate={closeSidebar} />

      <div className="workspace-main">
        <WorkspaceTopbar
          breadcrumb={breadcrumb}
          workspace={workspace}
          onToggleSidebar={() => setSidebarOpen((open) => !open)}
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

      <div className={`workspace-sidebar-backdrop ${sidebarOpen ? 'show' : ''}`} onClick={closeSidebar} />
    </div>
  )
}

export default WorkspaceLayout
