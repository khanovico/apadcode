import type { DashboardSummary } from '@modules/workspaces/api'

type Props = {
  summary: DashboardSummary | null
  loading: boolean
}

const DashboardTestsCard = ({ summary, loading }: Props) => {
  return (
    <div className="panel">
      <div className="eyebrow">Tests</div>
      <ul className="meta-list">
        {loading ? (
          <>
            {[0, 1].map((index) => (
              <li key={index}>
                <span className="dashboard-skeleton dashboard-skeleton-label" aria-hidden="true" />
                <span className="dashboard-skeleton dashboard-skeleton-value" aria-hidden="true" />
              </li>
            ))}
          </>
        ) : summary ? (
          <>
            <li>
              <span className="helper">Draft / Public</span>
              <strong>
                {summary.tests.draft} / {summary.tests.public}
              </strong>
            </li>
            <li>
              <span className="helper">Tests with no problems</span>
              <strong>{summary.tests.withoutProblems}</strong>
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

export default DashboardTestsCard

