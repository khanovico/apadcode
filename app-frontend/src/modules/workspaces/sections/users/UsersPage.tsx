import { useOutletContext } from 'react-router-dom'
import { WorkspaceMembership } from '../../api'

type OutletCtx = { workspace: WorkspaceMembership }

const UsersPage = () => {
  const { workspace } = useOutletContext<OutletCtx>()

  return (
    <div className="panel">
      <div className="panel-header">
        <div>
          <div className="eyebrow">Users</div>
          <h2 style={{ margin: '6px 0' }}>Members of {workspace.workspaceName}</h2>
          <p className="helper">
            User management UI will live here. For now, switch workspaces or manage invites from the API.
          </p>
        </div>
      </div>
      <div className="subtle-card" style={{ marginTop: '10px' }}>
        Role: <strong>{workspace.role}</strong> — Workspace: /{workspace.workspaceSlug}
      </div>
    </div>
  )
}

export default UsersPage
