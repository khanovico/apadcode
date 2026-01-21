import { useOutletContext } from 'react-router-dom'
import { WorkspaceMembership } from '../api'

type OutletCtx = { workspace: WorkspaceMembership }

const WorkspaceDashboardPage = () => {
  const { workspace } = useOutletContext<OutletCtx>()

  return (
    <div className="dashboard-grid">
      <div className="panel">
        <div className="eyebrow">Welcome</div>
        <h2 style={{ margin: '6px 0' }}>{workspace.workspaceName}</h2>
        <p className="helper">You are viewing the dashboard for /{workspace.workspaceSlug}.</p>
      </div>

      <div className="panel">
        <div className="eyebrow">Status</div>
        <ul className="meta-list">
          <li>
            <span className="helper">Role</span>
            <strong>{workspace.role}</strong>
          </li>
          <li>
            <span className="helper">Slug</span>
            <strong>/{workspace.workspaceSlug}</strong>
          </li>
        </ul>
      </div>
    </div>
  )
}

export default WorkspaceDashboardPage
