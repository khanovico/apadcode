import { useState, useEffect } from 'react'
import { useOutletContext, useLocation, useNavigate } from 'react-router-dom'
import { WorkspaceMembership } from '@modules/workspaces/api'
import { PERMISSIONS } from '@consts/permissions'
import { hasPermission } from '@modules/workspaces/permissions'
import Dropdown from '@ui/components/Dropdown'
import SettingsSidebar from './components/SettingsSidebar'
import WorkspaceSettings from './components/WorkspaceSettings'
import UserSettings from './components/UserSettings'

type OutletCtx = { workspace: WorkspaceMembership }

type SettingsTab = 'workspace' | 'user'

const SettingsListPage = () => {
  const { workspace } = useOutletContext<OutletCtx>()
  const location = useLocation()
  const navigate = useNavigate()
  const canManageWorkspace = hasPermission(workspace.role, PERMISSIONS.WORKSPACE_MANAGE)

  // Get initial tab from URL hash, default to workspace if permission available, otherwise user
  const getInitialTab = (): SettingsTab => {
    const hash = location.hash.replace('#', '')
    if (hash === 'workspace' && canManageWorkspace) return 'workspace'
    if (hash === 'user') return 'user'
    return canManageWorkspace ? 'workspace' : 'user'
  }

  const [selectedTab, setSelectedTab] = useState<SettingsTab>(getInitialTab)

  // Update tab when hash changes
  useEffect(() => {
    const hash = location.hash.replace('#', '')
    if (hash === 'workspace' && canManageWorkspace) {
      setSelectedTab('workspace')
    } else if (hash === 'user') {
      setSelectedTab('user')
    }
  }, [location.hash, canManageWorkspace])

  // Default to user settings if workspace manage permission is not available
  const effectiveTab = canManageWorkspace ? selectedTab : 'user'

  const handleTabChange = (tab: SettingsTab) => {
    setSelectedTab(tab)
    navigate(`${location.pathname}#${tab}`, { replace: true })
  }

  const tabOptions = [
    ...(canManageWorkspace ? [{ label: 'Workspace settings', value: 'workspace' as SettingsTab }] : []),
    { label: 'User settings', value: 'user' as SettingsTab },
  ]

  return (
    <div className="results-layout">
      <SettingsSidebar
        selectedTab={effectiveTab}
        onSelectTab={handleTabChange}
        canManageWorkspace={canManageWorkspace}
      />
      <div className="results-main">
        <div className="results-mobile-selector">
          <Dropdown
            value={effectiveTab}
            onChange={(val) => handleTabChange(val as SettingsTab)}
            options={tabOptions}
            placeholder="Select settings..."
          />
        </div>
        {effectiveTab === 'workspace' ? (
          <WorkspaceSettings workspace={workspace} />
        ) : (
          <UserSettings />
        )}
      </div>
    </div>
  )
}

export default SettingsListPage

