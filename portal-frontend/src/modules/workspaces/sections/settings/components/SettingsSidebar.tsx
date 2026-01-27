type Props = {
  selectedTab: 'workspace' | 'user'
  onSelectTab: (tab: 'workspace' | 'user') => void
  canManageWorkspace: boolean
}

const SettingsSidebar = ({ selectedTab, onSelectTab, canManageWorkspace }: Props) => {
  return (
    <aside className="results-sidebar">
      <div className="results-sidebar-header">
        <div className="eyebrow">Settings</div>
      </div>
      <div className="results-sidebar-list">
        {canManageWorkspace ? (
          <button
            type="button"
            className={`results-sidebar-item ${selectedTab === 'workspace' ? 'active' : ''}`}
            onClick={() => onSelectTab('workspace')}
          >
            <div className="results-sidebar-item-content">
              <div className="results-sidebar-item-title">Workspace settings</div>
            </div>
          </button>
        ) : null}
        <button
          type="button"
          className={`results-sidebar-item ${selectedTab === 'user' ? 'active' : ''}`}
          onClick={() => onSelectTab('user')}
        >
          <div className="results-sidebar-item-content">
            <div className="results-sidebar-item-title">User settings</div>
          </div>
        </button>
      </div>
    </aside>
  )
}

export default SettingsSidebar

