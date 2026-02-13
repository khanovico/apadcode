import type { DashboardInsights } from '@modules/workspaces/api'
import DashboardBarChart from './DashboardBarChart'

type Props = {
  insights: DashboardInsights | null
  loading: boolean
}

const toLabel = (status: string) =>
  status
    .replaceAll('_', ' ')
    .split(' ')
    .filter(Boolean)
    .map((part) => part[0].toUpperCase() + part.slice(1))
    .join(' ')

const DashboardPipelineCard = ({ insights, loading }: Props) => {
  return (
    <div className="panel">
      <div className="eyebrow">Pipeline Breakdown</div>
      {loading ? (
        <div className="dashboard-bar-skeleton" aria-hidden="true" />
      ) : !insights ? (
        <div className="helper">Pipeline analysis unavailable.</div>
      ) : (
        <>
          <div className="dashboard-chart-summary">
            <span className="chip subtle">Active: {insights.pipeline.active}</span>
            <span className="chip subtle">Completed: {insights.pipeline.finished}</span>
            <span className="chip subtle">Failed: {insights.pipeline.failed}</span>
          </div>
          <DashboardBarChart
            points={insights.pipeline.breakdown.map((item) => ({
              label: toLabel(item.status),
              value: item.count,
            }))}
          />
        </>
      )}
    </div>
  )
}

export default DashboardPipelineCard
