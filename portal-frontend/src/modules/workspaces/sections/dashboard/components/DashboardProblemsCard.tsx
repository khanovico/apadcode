import type { DashboardSummary } from '@modules/workspaces/api'

type Props = {
  summary: DashboardSummary | null
  loading: boolean
}

const DashboardProblemsCard = ({ summary, loading }: Props) => {
  return (
    <div className="panel">
      <div className="eyebrow">Problems</div>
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
              <span className="helper">Draft / Published</span>
              <strong>
                {summary.problems.draft} / {summary.problems.published}
              </strong>
            </li>
            <li>
              <span className="helper">Difficulty (E / M / H)</span>
              <strong>
                {summary.problems.easy} / {summary.problems.medium} / {summary.problems.hard}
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

export default DashboardProblemsCard

