import { useOutletContext, Link } from 'react-router-dom'
import { WorkspaceMembership } from '../../api'

type OutletCtx = { workspace: WorkspaceMembership }

const InvitesListPage = () => {
  const { workspace } = useOutletContext<OutletCtx>()

  return (
    <div className="panel">
      <div className="panel-header">
        <div>
          <div className="eyebrow">Invites</div>
          <h2 style={{ margin: '6px 0' }}>Candidate invites</h2>
          <p className="helper">Send interview links and track status across candidates.</p>
        </div>
        <Link className="button primary" to={`/${workspace.workspaceSlug}/invites/new`}>
          New invite
        </Link>
      </div>
      <div className="subtle-card" style={{ marginTop: '10px' }}>
        Invites list will render here with status chips and quick actions.
      </div>
    </div>
  )
}

export default InvitesListPage
