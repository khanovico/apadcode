import { useOutletContext, Link } from 'react-router-dom'
import { WorkspaceMembership } from '../../api'

type OutletCtx = { workspace: WorkspaceMembership }

const ProblemsListPage = () => {
  const { workspace } = useOutletContext<OutletCtx>()

  return (
    <div className="panel">
      <div className="panel-header">
        <div>
          <div className="eyebrow">Problems</div>
          <h2 style={{ margin: '6px 0' }}>Problem bank</h2>
          <p className="helper">Workspace scoped. Add reusable problems for your tests.</p>
        </div>
        <Link className="button primary" to={`/${workspace.workspaceSlug}/problems/new`}>
          New problem
        </Link>
      </div>
      <div className="subtle-card" style={{ marginTop: '10px' }}>
        Problem library will show here. Include filters for tags/difficulty and updated date.
      </div>
    </div>
  )
}

export default ProblemsListPage
