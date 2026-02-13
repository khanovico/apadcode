import { useRef } from 'react'
import {
  Bar,
  BarChart as RechartsBarChart,
  CartesianGrid,
  Tooltip,
  XAxis,
  YAxis,
} from 'recharts'
import useChartSize from './useChartSize'

type BarPoint = {
  label: string
  value: number
}

type Props = {
  points: BarPoint[]
}

const DashboardBarChart = ({ points }: Props) => {
  const containerRef = useRef<HTMLDivElement | null>(null)
  const { width, height } = useChartSize(containerRef)
  const canRender = width > 0 && height > 0

  return (
    <div className="dashboard-bar-chart" ref={containerRef}>
      {canRender ? (
        <RechartsBarChart
          width={width}
          height={height}
          data={points}
          layout="vertical"
          margin={{ top: 6, right: 8, bottom: 6, left: 8 }}
        >
          <CartesianGrid stroke="var(--border-soft)" strokeDasharray="3 3" horizontal={false} />
          <XAxis
            type="number"
            allowDecimals={false}
            axisLine={{ stroke: 'var(--border-soft)' }}
            tickLine={false}
            tick={{ fill: 'var(--text-muted)', fontSize: 11 }}
          />
          <YAxis
            type="category"
            dataKey="label"
            axisLine={false}
            tickLine={false}
            tick={{ fill: 'var(--text-secondary)', fontSize: 11 }}
            width={96}
          />
          <Tooltip
            contentStyle={{
              border: '1px solid var(--border-soft)',
              borderRadius: 8,
              background: 'var(--card-bg)',
              color: 'var(--text-primary)',
              fontSize: 12,
            }}
            cursor={{ fill: 'var(--pill-bg)' }}
          />
          <Bar dataKey="value" name="Count" fill="var(--accent-strong)" radius={[0, 4, 4, 0]} barSize={12} />
        </RechartsBarChart>
      ) : null}
    </div>
  )
}

export default DashboardBarChart
