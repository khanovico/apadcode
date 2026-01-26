import { useState } from 'react'
import { useOutletContext } from 'react-router-dom'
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
  const [selectedTab, setSelectedTab] = useState<SettingsTab>('workspace')
  const canManageWorkspace = hasPermission(workspace.role, PERMISSIONS.WORKSPACE_MANAGE)

  // Default to user settings if workspace manage permission is not available
  const effectiveTab = canManageWorkspace ? selectedTab : 'user'

  const tabOptions = [
    ...(canManageWorkspace ? [{ label: 'Workspace settings', value: 'workspace' as SettingsTab }] : []),
    { label: 'User settings', value: 'user' as SettingsTab },
  ]

  return (
    <div className="results-layout">
      <SettingsSidebar
        selectedTab={effectiveTab}
        onSelectTab={setSelectedTab}
        canManageWorkspace={canManageWorkspace}
      />
      <div className="results-main">
        <div className="results-mobile-selector">
          <Dropdown
            value={effectiveTab}
            onChange={(val) => setSelectedTab(val as SettingsTab)}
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

