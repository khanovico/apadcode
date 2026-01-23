import { Link, useOutletContext } from 'react-router-dom'
import { WorkspaceMembership } from '@modules/workspaces/api'

type OutletCtx = { workspace: WorkspaceMembership }

const TestsListPage = () => {
  const { workspace } = useOutletContext<OutletCtx>()

  return (
    <div className="panel">
      <div className="panel-header">
        <div>
          <div className="eyebrow">Tests</div>
          <h2 style={{ margin: '6px 0' }}>Interview templates</h2>
          <p className="helper">Combine problems with settings to reuse in invites.</p>
        </div>
        <Link className="button primary" to={`/${workspace.workspaceSlug}/tests/new`}>
          New test
        </Link>
      </div>
      <div className="subtle-card" style={{ marginTop: '10px' }}>
        Tests list will render here with problem counts and durations.
      </div>
    </div>
  )
}

export default TestsListPage
