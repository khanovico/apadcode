import { useOutletContext, useParams } from 'react-router-dom'
import { WorkspaceMembership } from '../../api'

type OutletCtx = { workspace: WorkspaceMembership }

const ProblemEditorPage = () => {
  const { workspace } = useOutletContext<OutletCtx>()
  const { problemId } = useParams()
  const isNew = !problemId

  return (
    <div className="panel">
      <div className="panel-header">
        <div>
          <div className="eyebrow">Problems</div>
          <h2 style={{ margin: '6px 0' }}>{isNew ? 'Create problem' : 'Edit problem'}</h2>
          <p className="helper">
            {isNew ? 'Draft a new coding challenge.' : `Editing problem ${problemId}.`}
          </p>
        </div>
      </div>
      <div className="subtle-card" style={{ marginTop: '10px' }}>
        Problem form (title, tags, difficulty, description, samples) and live preview will go here.
      </div>
    </div>
  )
}

export default ProblemEditorPage
