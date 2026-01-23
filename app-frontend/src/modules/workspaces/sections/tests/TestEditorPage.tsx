import { useOutletContext, useParams } from 'react-router-dom'
import { WorkspaceMembership } from '@modules/workspaces/api'

type OutletCtx = { workspace: WorkspaceMembership }

const TestEditorPage = () => {
  const { workspace } = useOutletContext<OutletCtx>()
  const { testId } = useParams()
  const isNew = !testId

  return (
    <div className="panel">
      <div className="panel-header">
        <div>
          <div className="eyebrow">Tests</div>
          <h2 style={{ margin: '6px 0' }}>{isNew ? 'Create test' : 'Edit test'}</h2>
          <p className="helper">
            {isNew
              ? 'Select problems and configure settings.'
              : `Editing test ${testId} for workspace ${workspace.workspaceSlug}.`}
          </p>
        </div>
      </div>
      <div className="subtle-card" style={{ marginTop: '10px' }}>
        Test builder will go here: problem picker, ordering, settings (time, languages, persona).
      </div>
    </div>
  )
}

export default TestEditorPage
