import type { DashboardSummary } from '@modules/workspaces/api'

type Props = {
  summary: DashboardSummary | null
  loading: boolean
}

const formatRatio = (value: number, total: number) => {
  if (!total) return '0%'
  return `${Math.round((value / total) * 100)}%`
}

const DashboardKeyMetricsCard = ({ summary, loading }: Props) => {
  return (
    <div className="panel">
      <div className="eyebrow">Key Metrics</div>
      <div className="dashboard-kpi-grid">
        {loading ? (
          <>
            {[0, 1, 2, 3].map((index) => (
              <div className="dashboard-kpi-item" key={index}>
                <span className="dashboard-skeleton dashboard-skeleton-label" aria-hidden="true" />
                <span className="dashboard-skeleton dashboard-skeleton-value" aria-hidden="true" />
                <span className="dashboard-skeleton dashboard-skeleton-text" aria-hidden="true" />
              </div>
            ))}
          </>
        ) : summary ? (
          <>
            <div className="dashboard-kpi-item">
              <span className="helper">Active members</span>
              <strong>
                {summary.members.active}/{summary.members.total}
              </strong>
              <span className="helper">{formatRatio(summary.members.active, summary.members.total)}</span>
            </div>
            <div className="dashboard-kpi-item">
              <span className="helper">Published problems</span>
              <strong>
                {summary.problems.published}/{summary.problems.total}
              </strong>
              <span className="helper">{formatRatio(summary.problems.published, summary.problems.total)}</span>
            </div>
            <div className="dashboard-kpi-item">
              <span className="helper">Public tests</span>
              <strong>
                {summary.tests.public}/{summary.tests.total}
              </strong>
              <span className="helper">{formatRatio(summary.tests.public, summary.tests.total)}</span>
            </div>
            <div className="dashboard-kpi-item">
              <span className="helper">Avg problems / test</span>
              <strong>{summary.tests.avgProblemsPerTest.toFixed(1)}</strong>
              <span className="helper">Across all tests</span>
            </div>
          </>
        ) : (
          <div className="helper">Analysis unavailable.</div>
        )}
      </div>
    </div>
  )
}

export default DashboardKeyMetricsCard

