import Icon from '@ui/components/Icon'
import { useToast } from '@ui/components/ToastContext'
import type { WorkspaceMembership } from '@modules/workspaces/api'

type Props = {
  workspace: WorkspaceMembership
  generatedAtLabel: string
  loading: boolean
}

const DashboardWelcomeCard = ({ workspace, generatedAtLabel, loading }: Props) => {
  const { push } = useToast()

  const shortWorkspaceId =
    workspace.workspaceId && workspace.workspaceId.length > 12
      ? `${workspace.workspaceId.slice(0, 6)}...${workspace.workspaceId.slice(-4)}`
      : workspace.workspaceId

  const copyWorkspaceId = async () => {
    if (!workspace.workspaceId) return
    try {
      await navigator.clipboard.writeText(workspace.workspaceId)
      push('Workspace ID copied', 'success', 2200)
    } catch {
      push('Could not copy workspace ID', 'error', 2600)
    }
  }

  return (
    <div className="panel">
      <div className="eyebrow">Welcome to</div>
      <h2 style={{ margin: '6px 0' }}>{workspace.workspaceName}</h2>
      <ul className="meta-list" style={{ marginTop: 10 }}>
        <li>
          <span className="helper">Workspace slug</span>
          <strong>/{workspace.workspaceSlug || '—'}</strong>
        </li>
        <li>
          <span className="helper">Workspace ID</span>
          <strong className="dashboard-workspace-id">
            <span>{shortWorkspaceId || '—'}</span>
            {workspace.workspaceId ? (
              <button
                type="button"
                className="dashboard-copy-id-button"
                aria-label="Copy workspace ID"
                title="Copy workspace ID"
                onClick={copyWorkspaceId}
              >
                <Icon name="copy" />
              </button>
            ) : null}
          </strong>
        </li>
        <li>
          <span className="helper">Your role</span>
          <strong>{workspace.role}</strong>
        </li>
        <li>
          <span className="helper">Last refresh</span>
          <strong>
            {loading ? (
              <span className="dashboard-skeleton dashboard-skeleton-inline" aria-hidden="true" />
            ) : (
              generatedAtLabel || '—'
            )}
          </strong>
        </li>
      </ul>
    </div>
  )
}

export default DashboardWelcomeCard
