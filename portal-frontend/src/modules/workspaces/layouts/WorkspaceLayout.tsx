import { useCallback, useEffect, useMemo, useState } from 'react'
import { Outlet, useLocation } from 'react-router-dom'
import { WORKSPACE_BREADCRUMB_LABELS, WORKSPACE_ROOT_LABEL } from '@consts/routePaths'
import { BreadcrumbContext, BreadcrumbItem } from '@modules/workspaces/context/BreadcrumbContext'
import { WorkspaceContextProvider } from '@modules/workspaces/context/WorkspaceContext'
import WorkspaceSidebar from '@modules/workspaces/components/WorkspaceSidebar'
import WorkspaceTopbar from '@modules/workspaces/components/WorkspaceTopbar'
import { useWorkspaceAccess } from '@modules/workspaces/hooks/useWorkspaceAccess'
import { buildWorkspaceNav } from '@modules/workspaces/nav'
import LoadingState from '@ui/components/LoadingState'

const WorkspaceLayout = () => {
  const location = useLocation()
  const { workspace, loading, error, signOut, switchWorkspace } = useWorkspaceAccess()
  const navItems = useMemo(() => buildWorkspaceNav(workspace?.workspaceId || ''), [workspace?.workspaceId])
  const [sidebarOpen, setSidebarOpen] = useState(false)
  const [breadcrumbOverride, setBreadcrumbOverrideState] = useState<{
    path: string
    items: BreadcrumbItem[]
  } | null>(null)

  const computedBreadcrumb = useMemo(() => {
    const parts = location.pathname.split('/').filter(Boolean)
    if (parts.length === 0) return []

    const flatNav = navItems.flatMap((item) => [item, ...(item.children ?? [])])
    const slug = parts[0]
    const base = `/${slug}`

    // root (dashboard) breadcrumb only when at base
    const crumbs: { label: string; to: string }[] = []
    if (parts.length === 1) {
      crumbs.push({ label: WORKSPACE_ROOT_LABEL, to: base })
      return crumbs
    }

    let accum = base
    // iterate remaining segments after slug
    parts.slice(1).forEach((part) => {
      accum = `${accum}/${part}`
      const stripSlug = accum.replace(`/${slug}`, '') || '/'
      const override = WORKSPACE_BREADCRUMB_LABELS[stripSlug]
      const exact = flatNav.find((n) => n.to === accum)
      const label = override || (exact ? exact.label : decodeURIComponent(part))
      crumbs.push({ label, to: accum })
    })

    return crumbs
  }, [location.pathname, navItems])

  const breadcrumb = useMemo(() => {
    if (breadcrumbOverride && breadcrumbOverride.path === location.pathname) {
      return breadcrumbOverride.items
    }
    return computedBreadcrumb
  }, [breadcrumbOverride, computedBreadcrumb, location.pathname])

  const setBreadcrumbOverride = useCallback(
    (items: BreadcrumbItem[] | null) => {
      if (!items) {
        setBreadcrumbOverrideState(null)
        return
      }
      setBreadcrumbOverrideState((prev) => {
        const samePath = prev?.path === location.pathname
        const sameItems =
          !!prev &&
          prev.items.length === items.length &&
          prev.items.every((item, idx) => item.label === items[idx].label && item.to === items[idx].to)
        if (samePath && sameItems) return prev
        return { path: location.pathname, items }
      })
    },
    [location.pathname],
  )
  const breadcrumbValue = useMemo(() => ({ setBreadcrumbOverride }), [setBreadcrumbOverride])

  const closeSidebar = useCallback(() => setSidebarOpen(false), [])
  const toggleSidebar = useCallback(() => setSidebarOpen((open) => !open), [])

  // close mobile sidebar when navigation changes
  useEffect(() => {
    closeSidebar()
  }, [closeSidebar, location.pathname])

  return (
    <WorkspaceContextProvider initialWorkspace={workspace} workspaceId={workspace?.workspaceId || ''}>
      <div className={`workspace-shell ${sidebarOpen ? 'nav-open' : ''}`}>
        <WorkspaceSidebar workspace={workspace} navItems={navItems} isOpen={sidebarOpen} onNavigate={closeSidebar} />

        <div className="workspace-main">
          <WorkspaceTopbar
            breadcrumb={breadcrumb}
            workspace={workspace}
            onToggleSidebar={toggleSidebar}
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
                  <LoadingState message="Loading workspace..." variant="inline" />
                )}
              </div>
            ) : (
              <BreadcrumbContext.Provider value={breadcrumbValue}>
                <Outlet context={{ workspace }} />
              </BreadcrumbContext.Provider>
            )}
          </main>
        </div>

        <div className={`workspace-sidebar-backdrop ${sidebarOpen ? 'show' : ''}`} onClick={closeSidebar} />
      </div>
    </WorkspaceContextProvider>
  )
}

export default WorkspaceLayout
