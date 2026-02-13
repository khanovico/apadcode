import type { DashboardInsights } from '@modules/workspaces/api'

type Props = {
  insights: DashboardInsights | null
  loading: boolean
}

const DashboardActionNeededCard = ({ insights, loading }: Props) => {
  const items = insights
    ? [
        { label: 'Draft problems', value: insights.actionNeeded.draftProblems },
        { label: 'Draft tests', value: insights.actionNeeded.draftTests },
        { label: 'Tests without problems', value: insights.actionNeeded.testsWithoutProblems },
        { label: 'Pending invites', value: insights.actionNeeded.pendingInvites },
        { label: 'Stalled interview runs', value: insights.actionNeeded.stalledInterviewRuns },
        { label: 'Stalled evaluation runs', value: insights.actionNeeded.stalledEvaluationRuns },
      ]
    : []

  return (
    <div className="panel">
      <div className="eyebrow">Action Needed</div>
      {loading ? (
        <ul className="dashboard-action-list">
          {[0, 1, 2].map((index) => (
            <li key={index}>
              <span className="dashboard-skeleton dashboard-skeleton-label" aria-hidden="true" />
              <span className="dashboard-skeleton dashboard-skeleton-value" aria-hidden="true" />
            </li>
          ))}
        </ul>
      ) : !insights ? (
        <div className="helper">Action summary unavailable.</div>
      ) : (
        <>
          <ul className="dashboard-action-list">
            {items.map((item) => (
              <li key={item.label}>
                <span>{item.label}</span>
                <strong className={item.value > 0 ? 'hot' : ''}>{item.value}</strong>
              </li>
            ))}
          </ul>
          <div className="dashboard-action-footer">
            <span className="helper">Total actionable signals</span>
            <strong>{insights.actionNeeded.total}</strong>
          </div>
        </>
      )}
    </div>
  )
}

export default DashboardActionNeededCard
