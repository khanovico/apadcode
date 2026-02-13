import type { DashboardInsights } from '@modules/workspaces/api'

type Props = {
  insights: DashboardInsights | null
  loading: boolean
}

const DashboardTopTestsCard = ({ insights, loading }: Props) => {
  return (
    <div className="panel">
      <div className="eyebrow">Top Tests</div>
      {loading ? (
        <ul className="dashboard-ranked-list">
          {[0, 1, 2].map((index) => (
            <li key={index} className="dashboard-ranked-item">
              <span className="dashboard-skeleton dashboard-skeleton-label" aria-hidden="true" />
              <span className="dashboard-skeleton dashboard-skeleton-value" aria-hidden="true" />
            </li>
          ))}
        </ul>
      ) : !insights || insights.topTests.length === 0 ? (
        <div className="helper">No invites found in this window.</div>
      ) : (
        <ul className="dashboard-ranked-list">
          {insights.topTests.map((test) => (
            <li key={test.testId} className="dashboard-ranked-item">
              <div>
                <strong>{test.name}</strong>
                <div className="helper">
                  Invites {test.totalInvites} • Finished {test.finishedInvites}
                </div>
              </div>
              <div className="dashboard-ranked-metrics">
                <span className="chip subtle">{Math.round(test.completionRate)}% complete</span>
                <span className="chip subtle">Avg {test.avgScore.toFixed(1)}</span>
              </div>
            </li>
          ))}
        </ul>
      )}
    </div>
  )
}

export default DashboardTopTestsCard
