import DashboardTrendCard from './DashboardTrendCard'

type Props = {
  workspaceId: string
}

const DashboardInterviewTrendCard = ({ workspaceId }: Props) => {
  return <DashboardTrendCard workspaceId={workspaceId} metric="interviews" />
}

export default DashboardInterviewTrendCard
