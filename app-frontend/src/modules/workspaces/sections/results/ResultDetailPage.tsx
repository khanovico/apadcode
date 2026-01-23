import { useOutletContext, useParams } from 'react-router-dom'
import { WorkspaceMembership } from '@modules/workspaces/api'

type OutletCtx = { workspace: WorkspaceMembership }

const ResultDetailPage = () => {
  const { workspace } = useOutletContext<OutletCtx>()
  const { resultId } = useParams()

  return (
    <div className="panel">
      <div className="panel-header">
        <div>
          <div className="eyebrow">Results</div>
          <h2 style={{ margin: '6px 0' }}>Result details</h2>
          <p className="helper">Report view for {resultId} in /{workspace.workspaceSlug}.</p>
        </div>
      </div>
      <div className="subtle-card" style={{ marginTop: '10px' }}>
        Tabs for Transcript, Code, Scores, and Timeline will appear here alongside AI recommendations.
      </div>
    </div>
  )
}

export default ResultDetailPage
