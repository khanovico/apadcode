import { useOutletContext } from 'react-router-dom'
import { WorkspaceMembership } from '@modules/workspaces/api'

type OutletCtx = { workspace: WorkspaceMembership }

const ResultsListPage = () => {
  const { workspace } = useOutletContext<OutletCtx>()

  return (
    <div className="panel">
      <div className="panel-header">
        <div>
          <div className="eyebrow">Results</div>
          <h2 style={{ margin: '6px 0' }}>Interview results</h2>
          <p className="helper">Browse completed sessions and drill into reports.</p>
        </div>
      </div>
      <div className="subtle-card" style={{ marginTop: '10px' }}>
        Results table will render here with filters for status and date.
      </div>
    </div>
  )
}

export default ResultsListPage
