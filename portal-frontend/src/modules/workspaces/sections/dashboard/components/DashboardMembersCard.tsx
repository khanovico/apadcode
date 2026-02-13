import type { DashboardSummary } from '@modules/workspaces/api'

type Props = {
  summary: DashboardSummary | null
  loading: boolean
}

const DashboardMembersCard = ({ summary, loading }: Props) => {
  return (
    <div className="panel">
      <div className="eyebrow">Members</div>
      <ul className="meta-list">
        {loading ? (
          <>
            {[0, 1, 2].map((index) => (
              <li key={index}>
                <span className="dashboard-skeleton dashboard-skeleton-label" aria-hidden="true" />
                <span className="dashboard-skeleton dashboard-skeleton-value" aria-hidden="true" />
              </li>
            ))}
          </>
        ) : summary ? (
          <>
            <li>
              <span className="helper">Total</span>
              <strong>{summary.members.total}</strong>
            </li>
            <li>
              <span className="helper">Invited</span>
              <strong>{summary.members.invited}</strong>
            </li>
            <li>
              <span className="helper">Owners / Admins / Members</span>
              <strong>
                {summary.members.owners} / {summary.members.admins} / {summary.members.members}
              </strong>
            </li>
          </>
        ) : (
          <li>
            <span className="helper">Status</span>
            <strong>—</strong>
          </li>
        )}
      </ul>
    </div>
  )
}

export default DashboardMembersCard

