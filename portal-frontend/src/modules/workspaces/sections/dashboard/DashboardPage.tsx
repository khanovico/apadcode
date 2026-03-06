import { useEffect, useMemo, useState } from 'react'
import { useOutletContext } from 'react-router-dom'
import {
  type DashboardInsights,
  type DashboardSummary,
  type WorkspaceMembership,
  workspaceApi,
} from '@modules/workspaces/api'
import { useToast } from '@ui/components/ToastContext'
import DashboardActionNeededCard from './components/DashboardActionNeededCard'
import DashboardInterviewTrendCard from './components/DashboardInterviewTrendCard'
import DashboardKeyMetricsCard from './components/DashboardKeyMetricsCard'
import DashboardMembersCard from './components/DashboardMembersCard'
import DashboardInvitesTrendCard from './components/DashboardInvitesTrendCard'
import DashboardPipelineCard from './components/DashboardPipelineCard'
import DashboardProblemsCard from './components/DashboardProblemsCard'
import DashboardTestsCard from './components/DashboardTestsCard'
import DashboardTopTestsCard from './components/DashboardTopTestsCard'
import DashboardWelcomeCard from './components/DashboardWelcomeCard'

type OutletCtx = { workspace: WorkspaceMembership }

const DashboardPage = () => {
  const { workspace } = useOutletContext<OutletCtx>()
  const [summary, setSummary] = useState<DashboardSummary | null>(null)
  const [summaryLoading, setSummaryLoading] = useState(true)
  const [summaryError, setSummaryError] = useState('')
  const [insights, setInsights] = useState<DashboardInsights | null>(null)
  const [insightsLoading, setInsightsLoading] = useState(true)
  const [insightsError, setInsightsError] = useState('')
  const [insightsRangeDays, setInsightsRangeDays] = useState(30)
  const { push } = useToast()

  useEffect(() => {
    if (!workspace.workspaceId) {
      setSummaryLoading(false)
      return
    }
    let cancelled = false
    setSummaryLoading(true)
    setSummaryError('')
    setSummary(null)
    workspaceApi
      .getDashboardSummary(workspace.workspaceId)
      .then((res) => {
        if (cancelled) return
        setSummary(res)
      })
      .catch((err: unknown) => {
        if (cancelled) return
        const msg = err instanceof Error ? err.message : 'Failed to load dashboard summary'
        setSummaryError(msg)
        push(msg, 'error')
      })
      .finally(() => {
        if (!cancelled) {
          setSummaryLoading(false)
        }
      })
    return () => {
      cancelled = true
    }
  }, [workspace.workspaceId, push])

  useEffect(() => {
    if (!workspace.workspaceId) {
      setInsightsLoading(false)
      return
    }
    let cancelled = false
    setInsightsLoading(true)
    setInsightsError('')
    setInsights(null)
    workspaceApi
      .getDashboardInsights(workspace.workspaceId, insightsRangeDays)
      .then((res) => {
        if (cancelled) return
        setInsights(res)
      })
      .catch((err: unknown) => {
        if (cancelled) return
        const msg = err instanceof Error ? err.message : 'Failed to load dashboard insights'
        setInsightsError(msg)
        push(msg, 'error')
      })
      .finally(() => {
        if (!cancelled) {
          setInsightsLoading(false)
        }
      })
    return () => {
      cancelled = true
    }
  }, [workspace.workspaceId, insightsRangeDays, push])

  const generatedAtText = useMemo(() => {
    if (!summary?.generatedAt) return ''
    return new Date(summary.generatedAt * 1000).toLocaleString()
  }, [summary?.generatedAt])

  return (
    <>
      {summaryError ? (
        <div className="panel" style={{ marginBottom: 12 }}>
          <div className="helper helper-error">{summaryError}</div>
        </div>
      ) : null}
      {insightsError ? (
        <div className="panel" style={{ marginBottom: 12 }}>
          <div className="helper helper-error">{insightsError}</div>
        </div>
      ) : null}
      <div className="dashboard-grid">
        <div className="dashboard-col-3">
          <DashboardWelcomeCard
            workspace={workspace}
            generatedAtLabel={generatedAtText}
            loading={summaryLoading}
          />
        </div>
        <div className="dashboard-col-5">
          <DashboardKeyMetricsCard summary={summary} loading={summaryLoading} />
        </div>
        <div className="dashboard-col-4">
          <DashboardActionNeededCard insights={insights} loading={insightsLoading} />
        </div>

        <div className="dashboard-col-6">
          <DashboardInvitesTrendCard workspaceId={workspace.workspaceId} />
        </div>
        <div className="dashboard-col-6">
          <DashboardInterviewTrendCard workspaceId={workspace.workspaceId} />
        </div>

        <div className="dashboard-col-4">
          <DashboardPipelineCard
            insights={insights}
            loading={insightsLoading}
            rangeDays={insightsRangeDays}
            onRangeDaysChange={setInsightsRangeDays}
          />
        </div>
        <div className="dashboard-col-8">
          <DashboardTopTestsCard insights={insights} loading={insightsLoading} />
        </div>

        <div className="dashboard-col-4">
          <DashboardMembersCard summary={summary} loading={summaryLoading} />
        </div>
        <div className="dashboard-col-4">
          <DashboardProblemsCard summary={summary} loading={summaryLoading} />
        </div>
        <div className="dashboard-col-4">
          <DashboardTestsCard summary={summary} loading={summaryLoading} />
        </div>
      </div>
    </>
  )
}

export default DashboardPage
