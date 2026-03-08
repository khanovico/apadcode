import { useEffect, useMemo, useState } from 'react'
import { Link, useLocation, useOutletContext, useParams } from 'react-router-dom'
import { WORKSPACE_ROUTES } from '@consts/routePaths'
import { workspaceApi, type CandidateInvite, type TestConfig, type TestTemplate, type WorkspaceMembership } from '@modules/workspaces/api'
import LoadingState from '@ui/components/LoadingState'
import StarRating from '@ui/components/StarRating'
import Table, { Column } from '@ui/components/table'
import { useToast } from '@ui/components/ToastContext'
import type { InvitesTableState } from './components/InvitesTable'
import { formatInviteDate, getCriterionExplanation, getOverallScore, getStatusChipClass, getStatusLabel } from './utils'

type OutletCtx = { workspace: WorkspaceMembership }

type ResultLocationState = {
  invite?: CandidateInvite
  testId?: string
  testName?: string
  listState?: {
    selectedTestId?: string
    invitesState?: InvitesTableState
  }
}

type CriterionRow = {
  id: string
  name: string
  description?: string
  score?: number
  explanation?: string
}

const formatScore = (score: number | null | undefined) => {
  if (typeof score === 'number' && !Number.isNaN(score)) {
    return score.toFixed(1)
  }
  return 'N/A'
}

const ResultDetailPage = () => {
  const { workspace } = useOutletContext<OutletCtx>()
  const { resultId } = useParams()
  const location = useLocation()
  const { push } = useToast()
  const state = location.state as ResultLocationState | null
  const [invite, setInvite] = useState<CandidateInvite | null>(state?.invite ?? null)
  const [test, setTest] = useState<TestTemplate | null>(null)
  const [config, setConfig] = useState<TestConfig | null>(null)
  const [loading, setLoading] = useState(false)
  const [error, setError] = useState<string | null>(null)

  const queryTestId = useMemo(() => new URLSearchParams(location.search).get('testId') || '', [location.search])
  const resolvedTestId = state?.testId || invite?.testId || queryTestId || ''

  useEffect(() => {
    if (state?.invite && state.invite.id === resultId) {
      setInvite(state.invite)
    }
  }, [state?.invite, resultId])

  useEffect(() => {
    if (invite && invite.id !== resultId) {
      setInvite(null)
    }
  }, [invite, resultId])

  useEffect(() => {
    if (!workspace.workspaceId) return
    let active = true
    workspaceApi
      .getTestConfig(workspace.workspaceId)
      .then((res) => {
        if (active) setConfig(res)
      })
      .catch((err: unknown) => {
        const msg = err instanceof Error ? err.message : 'Failed to load scoring criteria'
        push(msg, 'error')
      })
    return () => {
      active = false
    }
  }, [workspace.workspaceId, push])

  useEffect(() => {
    if (!workspace.workspaceId || !resolvedTestId) return
    let active = true
    workspaceApi
      .getTest(workspace.workspaceId, resolvedTestId)
      .then((res) => {
        if (active) setTest(res)
      })
      .catch((err: unknown) => {
        const msg = err instanceof Error ? err.message : 'Failed to load test details'
        push(msg, 'error')
      })
    return () => {
      active = false
    }
  }, [workspace.workspaceId, resolvedTestId, push])

  useEffect(() => {
    if (!workspace.workspaceId || !resolvedTestId || !resultId) return
    if (invite && invite.id === resultId) return
    let active = true
    const loadInvite = async () => {
      setLoading(true)
      setError(null)
      try {
        let page = 1
        const pageSize = 50
        let totalPages = 1
        while (page <= totalPages) {
          const res = await workspaceApi.listCandidateInvites(workspace.workspaceId, resolvedTestId, page, pageSize, {
            sortBy: 'createdAt',
            sortDir: 'desc',
          })
          totalPages = res.totalPages || 1
          const found = res.items.find((item) => item.id === resultId)
          if (found) {
            if (active) setInvite(found)
            return
          }
          page += 1
        }
        if (active) setError('Result not found. Return to the results list to select a candidate.')
      } catch (err: unknown) {
        const msg = err instanceof Error ? err.message : 'Failed to load result details'
        if (active) {
          setError(msg)
          push(msg, 'error')
        }
      } finally {
        if (active) setLoading(false)
      }
    }
    loadInvite()
    return () => {
      active = false
    }
  }, [workspace.workspaceId, resolvedTestId, resultId, invite, push])

  const criteriaMap = useMemo(() => {
    const map = new Map<string, { name: string; description?: string }>()
    config?.scoringCriteria?.forEach((criterion) => {
      map.set(criterion.id, { name: criterion.name, description: criterion.description })
    })
    return map
  }, [config])

  const criteriaRows = useMemo<CriterionRow[]>(() => {
    const criteria = invite?.result?.criteria ?? []
    const rows = criteria.map((criterion) => {
      const meta = criteriaMap.get(criterion.id)
      return {
        id: criterion.id,
        name: meta?.name || criterion.id,
        description: meta?.description,
        score: criterion.score,
        explanation: getCriterionExplanation(criterion),
      }
    })
    if (test?.scoringCriteria?.length) {
      const order = new Map(test.scoringCriteria.map((id, index) => [id, index]))
      rows.sort((a, b) => (order.get(a.id) ?? Number.MAX_SAFE_INTEGER) - (order.get(b.id) ?? Number.MAX_SAFE_INTEGER))
    }
    return rows
  }, [invite?.result?.criteria, criteriaMap, test?.scoringCriteria])

  const scoredCount = useMemo(
    () => criteriaRows.filter((row) => typeof row.score === 'number' && !Number.isNaN(row.score)).length,
    [criteriaRows],
  )
  const overallScore = invite ? getOverallScore(invite) : null
  const summaryText = invite?.result?.summary || ''
  const testName = test?.name || state?.testName || 'Test'
  const status = invite?.status || 'pending'
  const backState =
    state?.listState ??
    (resolvedTestId
      ? {
          selectedTestId: resolvedTestId,
          invitesState: undefined,
        }
      : undefined)
  const resultSearch = resolvedTestId ? `?testId=${encodeURIComponent(resolvedTestId)}` : ''
  const processPath = resultId ? WORKSPACE_ROUTES.resultProcess(workspace.workspaceId, resultId) : ''
  const canOpenProcess = Boolean(processPath) && status === 'finished'

  const criteriaColumns: Column<CriterionRow>[] = useMemo(
    () => [
      {
        key: 'name',
        label: 'Criterion',
        render: (row) => (
          <div>
            <strong>{row.name}</strong>
            {row.description ? <div className="helper">{row.description}</div> : null}
          </div>
        ),
      },
      {
        key: 'score',
        label: 'Score',
        align: 'right',
        width: '120px',
        render: (row) => <span className="helper">{formatScore(row.score)}</span>,
      },
      {
        key: 'rating',
        label: 'Rating',
        align: 'right',
        width: '120px',
        render: (row) => <StarRating value={row.score} />,
      },
      {
        key: 'explanation',
        label: 'Explanation',
        render: (row) =>
          row.explanation ? <span>{row.explanation}</span> : <span className="helper">No explanation yet.</span>,
      },
    ],
    [],
  )

  return (
    <div className="panel">
      <div className="panel-header">
        <div>
          <div className="eyebrow">Results</div>
          <h2 style={{ margin: '6px 0' }}>{invite?.candidateEmail || 'Result details'}</h2>
          <p className="helper">
            {testName}
            {resultId ? ` - Invite ${resultId}` : ''}
          </p>
        </div>
        <div className="editor-actions">
          {canOpenProcess ? (
            <Link className="button success small" to={`${processPath}${resultSearch}`} state={{ ...state, testId: resolvedTestId }}>
              Process
            </Link>
          ) : null}
          <Link className="button ghost small" to={WORKSPACE_ROUTES.results(workspace.workspaceId)} state={backState}>
            Back to results
          </Link>
        </div>
      </div>

      {!resolvedTestId ? (
        <div className="subtle-card" style={{ marginTop: 12 }}>
          Select a test from the results list to view detailed scores.
        </div>
      ) : null}

      {error ? (
        <div className="subtle-card" style={{ marginTop: 12 }}>
          {error}
        </div>
      ) : null}

      {loading && !invite ? (
        <div className="subtle-card" style={{ marginTop: 12 }}>
          <LoadingState message="Loading result details..." variant="inline" />
        </div>
      ) : null}

      {invite ? (
        <div className="result-detail-grid">
          {invite.status !== 'finished' || !invite.result ? (
            <div className="subtle-card">
              Results are not available yet. Current status is {getStatusLabel(invite.status)}.
            </div>
          ) : null}

          <section className="test-section">
            <div className="test-section-header">
              <div>
                <h3>Overview</h3>
                <p className="helper">Candidate status and timing for this invite.</p>
              </div>
              <span className={getStatusChipClass(status)}>{getStatusLabel(status)}</span>
            </div>
            <div className="result-meta-grid">
              <div className="result-meta-item">
                <div className="eyebrow">Candidate</div>
                <strong>{invite.candidateEmail}</strong>
              </div>
              <div className="result-meta-item">
                <div className="eyebrow">Test</div>
                <strong>{testName}</strong>
              </div>
              <div className="result-meta-item">
                <div className="eyebrow">Invited</div>
                <span className="helper">{formatInviteDate(invite.createdAt)}</span>
              </div>
              <div className="result-meta-item">
                <div className="eyebrow">Finished</div>
                <span className="helper">{formatInviteDate(invite.updatedAt)}</span>
              </div>
            </div>
          </section>

          <section className="test-section">
            <div className="test-section-header">
              <div>
                <h3>Score summary</h3>
                <p className="helper">Overall rating and evaluator notes.</p>
              </div>
            </div>
            <div className="result-summary-grid">
              <div className="result-summary-card">
                <div className="eyebrow">Overall score</div>
                <div className="result-score-value">{formatScore(overallScore)}</div>
                <div className="helper">Average across criteria</div>
              </div>
              <div className="result-summary-card">
                <div className="eyebrow">Scored criteria</div>
                <div className="result-score-value">{scoredCount}</div>
                <div className="helper">{criteriaRows.length} total</div>
              </div>
              <div className="result-summary-card">
                <div className="eyebrow">Status</div>
                <div className="result-score-value">{getStatusLabel(status)}</div>
                <div className="helper">Finished {formatInviteDate(invite.updatedAt)}</div>
              </div>
            </div>
            <div className="subtle-card" style={{ marginTop: 10 }}>
              {summaryText || 'No overall summary yet.'}
            </div>
          </section>

          <section className="test-section">
            <div className="test-section-header">
              <div>
                <h3>Score breakdown</h3>
                <p className="helper">Detailed scores and explanations per criterion.</p>
              </div>
            </div>
            <Table
              columns={criteriaColumns}
              rows={criteriaRows}
              loading={loading && criteriaRows.length === 0}
              emptyMessage="No scored criteria yet."
            />
          </section>
        </div>
      ) : null}
    </div>
  )
}

export default ResultDetailPage
