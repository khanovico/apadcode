import { useRef } from 'react'
import {
  CartesianGrid,
  Line,
  LineChart as RechartsLineChart,
  Tooltip,
  XAxis,
  YAxis,
} from 'recharts'
import useChartSize from './useChartSize'

type LinePoint = {
  label: string
  value: number
}

type Props = {
  points: LinePoint[]
  lineLabel: string
  lineColor: string
}

const DashboardLineChart = ({ points, lineLabel, lineColor }: Props) => {
  const containerRef = useRef<HTMLDivElement | null>(null)
  const { width, height } = useChartSize(containerRef)
  const canRender = width > 0 && height > 0

  return (
    <div className="dashboard-line-chart" ref={containerRef}>
      {canRender ? (
        <RechartsLineChart
          width={width}
          height={height}
          data={points}
          margin={{ top: 8, right: 8, bottom: 0, left: 0 }}
        >
          <CartesianGrid stroke="var(--border-soft)" strokeDasharray="3 3" vertical={false} />
          <XAxis
            dataKey="label"
            axisLine={{ stroke: 'var(--border-soft)' }}
            tickLine={false}
            tick={{ fill: 'var(--text-muted)', fontSize: 11 }}
            minTickGap={20}
          />
          <YAxis
            allowDecimals={false}
            axisLine={false}
            tickLine={false}
            tick={{ fill: 'var(--text-muted)', fontSize: 11 }}
            width={28}
          />
          <Tooltip
            contentStyle={{
              border: '1px solid var(--border-soft)',
              borderRadius: 8,
              background: 'var(--card-bg)',
              color: 'var(--text-primary)',
              fontSize: 12,
            }}
            cursor={{ stroke: 'var(--border-soft)' }}
            formatter={(value: number) => [value, lineLabel]}
          />
          <Line
            type="monotone"
            dataKey="value"
            name={lineLabel}
            stroke={lineColor}
            strokeWidth={2.5}
            dot={false}
          />
        </RechartsLineChart>
      ) : null}
    </div>
  )
}

export default DashboardLineChart
