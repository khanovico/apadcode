import type { DashboardInsights } from '@modules/workspaces/api'
import Dropdown from '@ui/components/Dropdown'
import DashboardBarChart from './DashboardBarChart'

type Props = {
  insights: DashboardInsights | null
  loading: boolean
  rangeDays: number
  onRangeDaysChange: (days: number) => void
}

const toLabel = (status: string) =>
  status
    .replaceAll('_', ' ')
    .split(' ')
    .filter(Boolean)
    .map((part) => part[0].toUpperCase() + part.slice(1))
    .join(' ')

const RANGE_OPTIONS = [7, 14, 30, 60, 90, 180, 365].map((days) => ({
  label: `Last ${days} day${days > 1 ? 's' : ''}`,
  value: String(days),
}))

const DashboardPipelineCard = ({ insights, loading, rangeDays, onRangeDaysChange }: Props) => {
  return (
    <div className="panel dashboard-panel-chart">
      <div className="dashboard-widget-header">
        <div>
          <div className="eyebrow">Pipeline Breakdown</div>
          <div className="helper">Status distribution by invite state</div>
        </div>
        <div className="dashboard-widget-controls">
          <Dropdown
            value={String(rangeDays)}
            options={RANGE_OPTIONS}
            onChange={(value) => {
              const next = Number(value)
              if (!Number.isFinite(next) || next <= 0) return
              onRangeDaysChange(next)
            }}
            size="sm"
            closeOnSelect
            className="dashboard-range-dropdown"
          />
        </div>
      </div>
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
            <span className="chip subtle">Range: Last {rangeDays} day{rangeDays > 1 ? 's' : ''}</span>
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
