import { useEffect, useMemo, useState } from 'react'
import {
  type DashboardInviteTrend,
  type DashboardTrendBucket,
  workspaceApi,
} from '@modules/workspaces/api'
import Dropdown from '@ui/components/Dropdown'
import DashboardLineChart from './DashboardLineChart'

type TrendMetric = 'invites' | 'interviews'

type Props = {
  workspaceId: string
  metric: TrendMetric
}

const BUCKET_OPTIONS: { label: string; value: DashboardTrendBucket }[] = [
  { label: 'Hourly', value: 'hour' },
  { label: 'Daily', value: 'day' },
  { label: 'Weekly', value: 'week' },
  { label: 'Monthly', value: 'month' },
]

const DEFAULT_RANGE_BY_BUCKET: Record<DashboardTrendBucket, number> = {
  hour: 24,
  day: 30,
  week: 12,
  month: 12,
}

const RANGE_OPTIONS_BY_BUCKET: Record<DashboardTrendBucket, number[]> = {
  hour: [6, 12, 24, 48, 72, 168],
  day: [7, 14, 30, 60, 90, 180, 365],
  week: [4, 8, 12, 24, 52],
  month: [3, 6, 12, 18, 24, 36],
}

const bucketUnit = (bucket: DashboardTrendBucket) => {
  if (bucket === 'hour') return 'hour'
  if (bucket === 'day') return 'day'
  if (bucket === 'week') return 'week'
  return 'month'
}

const rangeOptionsForBucket = (bucket: DashboardTrendBucket) => {
  const unit = bucketUnit(bucket)
  return RANGE_OPTIONS_BY_BUCKET[bucket].map((value) => ({
    label: `Last ${value} ${unit}${value > 1 ? 's' : ''}`,
    value: String(value),
  }))
}

const formatPointLabel = (
  bucket: DashboardTrendBucket,
  timestampUnix: number,
  bucketKey: string,
) => {
  const date = new Date(timestampUnix * 1000)
  if (bucket === 'hour') {
    return date.toLocaleTimeString([], { hour: '2-digit', minute: '2-digit' })
  }
  if (bucket === 'day') {
    return date.toLocaleDateString([], { month: 'short', day: 'numeric' })
  }
  if (bucket === 'month') {
    return date.toLocaleDateString([], { month: 'short', year: '2-digit' })
  }
  return bucketKey
}

const titleForMetric = (metric: TrendMetric) => {
  if (metric === 'invites') return 'Invite Trend'
  return 'Interview Trend'
}

const subtitleForMetric = (metric: TrendMetric) => {
  if (metric === 'invites') return 'Invites sent over time'
  return 'Interview starts over time'
}

const seriesLabelForMetric = (metric: TrendMetric) => {
  if (metric === 'invites') return 'Invites sent'
  return 'Interview starts'
}

const colorForMetric = (metric: TrendMetric) => {
  if (metric === 'invites') return 'var(--accent-strong)'
  return 'var(--success-strong)'
}

const DashboardTrendCard = ({ workspaceId, metric }: Props) => {
  const [bucket, setBucket] = useState<DashboardTrendBucket>('day')
  const [rangeValue, setRangeValue] = useState<number>(DEFAULT_RANGE_BY_BUCKET.day)
  const [trend, setTrend] = useState<DashboardInviteTrend | null>(null)
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState('')

  const rangeOptions = useMemo(() => rangeOptionsForBucket(bucket), [bucket])

  useEffect(() => {
    if (!workspaceId) {
      setLoading(false)
      setTrend(null)
      return
    }
    let cancelled = false
    setLoading(true)
    setError('')
    workspaceApi
      .getDashboardInviteTrend(workspaceId, bucket, rangeValue, metric === 'invites' ? 'invites' : 'interviews')
      .then((res) => {
        if (cancelled) return
        setTrend(res)
      })
      .catch((err: unknown) => {
        if (cancelled) return
        setTrend(null)
        setError(err instanceof Error ? err.message : 'Failed to load trend')
      })
      .finally(() => {
        if (!cancelled) {
          setLoading(false)
        }
      })
    return () => {
      cancelled = true
    }
  }, [bucket, rangeValue, workspaceId])

  const chartPoints = useMemo(() => {
    if (!trend) return []
    return trend.points.map((point) => ({
      label: formatPointLabel(trend.bucket, point.bucketStartAt, point.bucketKey),
      value: metric === 'invites' ? point.invitesSent : point.interviewStarts,
    }))
  }, [metric, trend])

  const total = useMemo(() => {
    return chartPoints.reduce((acc, point) => acc + point.value, 0)
  }, [chartPoints])

  return (
    <div className="panel dashboard-panel-chart">
      <div className="dashboard-widget-header">
        <div>
          <div className="eyebrow">{titleForMetric(metric)}</div>
          <div className="helper">{subtitleForMetric(metric)}</div>
        </div>
        <div className="dashboard-widget-controls">
          <Dropdown
            value={bucket}
            options={BUCKET_OPTIONS}
            onChange={(value) => {
              const nextBucket = value as DashboardTrendBucket
              setBucket(nextBucket)
              setRangeValue(DEFAULT_RANGE_BY_BUCKET[nextBucket])
            }}
            size="sm"
            closeOnSelect
            className="dashboard-bucket-dropdown"
          />
          <Dropdown
            value={String(rangeValue)}
            options={rangeOptions}
            onChange={(value) => setRangeValue(Number(value))}
            size="sm"
            closeOnSelect
            className="dashboard-range-dropdown"
          />
        </div>
      </div>

      {loading ? (
        <div className="dashboard-chart-skeleton" aria-hidden="true" />
      ) : error ? (
        <div className="helper helper-error">{error}</div>
      ) : chartPoints.length === 0 ? (
        <div className="helper">No activity found in this range.</div>
      ) : (
        <>
          <DashboardLineChart
            points={chartPoints}
            lineColor={colorForMetric(metric)}
            lineLabel={seriesLabelForMetric(metric)}
          />
          <div className="dashboard-chart-summary">
            <span className="chip subtle">Total: {total}</span>
            <span className="chip subtle">
              Range: Last {trend?.range ?? rangeValue} {bucketUnit(bucket)}
              {(trend?.range ?? rangeValue) > 1 ? 's' : ''}
            </span>
          </div>
        </>
      )}
    </div>
  )
}

export default DashboardTrendCard
