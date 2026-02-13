import DashboardTrendCard from './DashboardTrendCard'

type Props = {
  workspaceId: string
}

const DashboardInvitesTrendCard = ({ workspaceId }: Props) => {
  return <DashboardTrendCard workspaceId={workspaceId} metric="invites" />
}

export default DashboardInvitesTrendCard
