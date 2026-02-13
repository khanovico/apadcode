import {
  CartesianGrid,
  Line,
  LineChart as RechartsLineChart,
  ResponsiveContainer,
  Tooltip,
  XAxis,
  YAxis,
} from 'recharts'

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
  return (
    <div className="dashboard-line-chart">
      <ResponsiveContainer width="100%" height="100%">
        <RechartsLineChart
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
      </ResponsiveContainer>
    </div>
  )
}

export default DashboardLineChart
