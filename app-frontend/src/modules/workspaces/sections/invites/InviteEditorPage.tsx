import { useOutletContext, useParams } from 'react-router-dom'
import { WorkspaceMembership } from '../../api'

type OutletCtx = { workspace: WorkspaceMembership }

const InviteEditorPage = () => {
  const { workspace } = useOutletContext<OutletCtx>()
  const { inviteId } = useParams()
  const isNew = !inviteId

  return (
    <div className="panel">
      <div className="panel-header">
        <div>
          <div className="eyebrow">Invites</div>
          <h2 style={{ margin: '6px 0' }}>{isNew ? 'Create invite' : 'Edit invite'}</h2>
          <p className="helper">
            {isNew
              ? 'Choose a test and send a candidate link.'
              : `Editing invite ${inviteId} for /${workspace.workspaceSlug}.`}
          </p>
        </div>
      </div>
      <div className="subtle-card" style={{ marginTop: '10px' }}>
        Invite form will go here: candidate email, test selection, expiry, notes.
      </div>
    </div>
  )
}

export default InviteEditorPage
