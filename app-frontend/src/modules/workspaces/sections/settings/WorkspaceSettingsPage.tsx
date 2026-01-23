import { useOutletContext } from 'react-router-dom'
import { WorkspaceMembership } from '@modules/workspaces/api'

type OutletCtx = { workspace: WorkspaceMembership }

const WorkspaceSettingsPage = () => {
  const { workspace } = useOutletContext<OutletCtx>()

  return (
    <div className="panel">
      <div className="panel-header">
        <div>
          <div className="eyebrow">Settings</div>
          <h2 style={{ margin: '6px 0' }}>Workspace settings</h2>
          <p className="helper">Profile and defaults for /{workspace.workspaceSlug}.</p>
        </div>
      </div>
      <div className="subtle-card" style={{ marginTop: '10px' }}>
        Settings UI placeholder: workspace profile, notification defaults, AI persona defaults.
      </div>
    </div>
  )
}

export default WorkspaceSettingsPage
