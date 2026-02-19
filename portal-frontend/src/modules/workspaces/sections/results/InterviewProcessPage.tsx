import { useEffect, useMemo, useState } from 'react'
import { Link, useLocation, useOutletContext, useParams } from 'react-router-dom'
import { WORKSPACE_ROUTES } from '@consts/routePaths'
import {
  type CandidateInvite,
  type CandidateInviteCriteriaEvaluationLog,
  type CandidateInviteInterviewProcess,
  type CandidateInviteProcessChatTurn,
  type CandidateInviteProcessProblemLog,
  type WorkspaceMembership,
  workspaceApi,
} from '@modules/workspaces/api'
import Icon from '@ui/components/Icon'
import LoadingState from '@ui/components/LoadingState'
import { useToast } from '@ui/components/ToastContext'
import { CriteriaSignalCard, EmbeddedChatTurn, SectionHeader, SummaryStatCard } from './components/InterviewProcessBlocks'
import type { InvitesTableState } from './components/InvitesTable'
import { getStatusChipClass, getStatusLabel } from './utils'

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

const CANDIDATE_INVITE_STATUSES: CandidateInvite['status'][] = [
  'queued',
  'pending',
  'sent',
  'in_progress',
  'evaluating',
  'finished',
  'failed',
  'cancelled',
]

const CANDIDATE_INVITE_STATUS_SET: ReadonlySet<string> = new Set(CANDIDATE_INVITE_STATUSES)

const isCandidateInviteStatus = (status: string | undefined): status is CandidateInvite['status'] => {
  if (!status) return false
  return CANDIDATE_INVITE_STATUS_SET.has(status)
}

const normalizeCandidateInviteStatus = (status: string | undefined): CandidateInvite['status'] => {
  if (isCandidateInviteStatus(status)) return status
  return 'pending'
}

const formatTimestamp = (timestamp?: string) => {
  if (!timestamp) return '—'
  const parsed = new Date(timestamp)
  if (Number.isNaN(parsed.getTime())) return timestamp
  return parsed.toLocaleString()
}

const formatToolArgumentValue = (value: unknown) => {
  if (value === null) return 'null'
  if (typeof value === 'string') return value
  if (typeof value === 'number' || typeof value === 'boolean') return String(value)
  const text = JSON.stringify(value)
  if (!text) return '{}'
  if (text.length <= 80) return text
  return `${text.slice(0, 77)}...`
}

const summarizeToolCall = (name: string, args: Record<string, unknown> | undefined) => {
  if (!args || Object.keys(args).length === 0) return name
  const parts = Object.entries(args)
    .slice(0, 2)
    .map(([key, value]) => `${key}=${formatToolArgumentValue(value)}`)
  const suffix = Object.keys(args).length > 2 ? ', ...' : ''
  return `${name}(${parts.join(', ')}${suffix})`
}

const buildLogKey = (logId: string | undefined, index: number) => {
  const trimmed = (logId || '').trim()
  if (trimmed) return trimmed
  return `idx-${index}`
}

const groupCriteriaByReferenceLog = (criteriaEvaluations: CandidateInviteCriteriaEvaluationLog[]) => {
  const byReference = new Map<string, CandidateInviteCriteriaEvaluationLog[]>()
  criteriaEvaluations.forEach((entry) => {
    const referenceLog = entry.referenceLog?.trim()
    if (!referenceLog) return
    const existing = byReference.get(referenceLog) || []
    existing.push(entry)
    byReference.set(referenceLog, existing)
  })
  return byReference
}

const collectUnlinkedCriteriaEvaluations = (
  criteriaEvaluations: CandidateInviteCriteriaEvaluationLog[],
  problemLogs: CandidateInviteProcessProblemLog[],
) => {
  const knownLogIds = new Set(
    problemLogs
      .map((log) => log.logId?.trim())
      .filter((logId): logId is string => Boolean(logId)),
  )
  return criteriaEvaluations.filter((entry) => {
    const referenceLog = entry.referenceLog?.trim()
    if (!referenceLog) return true
    return !knownLogIds.has(referenceLog)
  })
}

const toggleLogKey = (prev: Set<string>, logKey: string) => {
  const next = new Set(prev)
  if (next.has(logKey)) {
    next.delete(logKey)
  } else {
    next.add(logKey)
  }
  return next
}

type TimestampedLogEntry = {
  logKey: string
  timestampMs: number
}

type ChatTurnMapping = {
  chatsByLogKey: Map<string, CandidateInviteProcessChatTurn[]>
  unmappedChatTurns: CandidateInviteProcessChatTurn[]
}

const parseTimestampMs = (timestamp?: string) => {
  if (!timestamp) return null
  const parsed = Date.parse(timestamp)
  if (Number.isNaN(parsed)) return null
  return parsed
}

const resolveLogIndexForChatTimestamp = (logs: TimestampedLogEntry[], timestampMs: number) => {
  if (logs.length === 0) return -1
  if (timestampMs <= logs[0].timestampMs) return 0
  let low = 0
  let high = logs.length - 1
  while (low <= high) {
    const mid = Math.floor((low + high) / 2)
    if (logs[mid].timestampMs <= timestampMs) {
      low = mid + 1
    } else {
      high = mid - 1
    }
  }
  return Math.max(0, high)
}

const mapChatTurnsToLogs = (problemLogs: CandidateInviteProcessProblemLog[], chatHistory: CandidateInviteProcessChatTurn[]): ChatTurnMapping => {
  const timestampedLogs = problemLogs
    .map((log, index): TimestampedLogEntry | null => {
      const timestampMs = parseTimestampMs(log.timestampUtc)
      if (timestampMs === null) return null
      return { logKey: buildLogKey(log.logId, index), timestampMs }
    })
    .filter((entry): entry is TimestampedLogEntry => entry !== null)
    .sort((left, right) => left.timestampMs - right.timestampMs)

  if (timestampedLogs.length === 0) {
    return { chatsByLogKey: new Map(), unmappedChatTurns: [...chatHistory] }
  }

  const chatsByLogKey = new Map<string, CandidateInviteProcessChatTurn[]>()
  const unmappedChatTurns: CandidateInviteProcessChatTurn[] = []

  chatHistory.forEach((turn) => {
    const timestampMs = parseTimestampMs(turn.timestampUtc)
    if (timestampMs === null) {
      unmappedChatTurns.push(turn)
      return
    }
    const logIndex = resolveLogIndexForChatTimestamp(timestampedLogs, timestampMs)
    if (logIndex < 0) {
      unmappedChatTurns.push(turn)
      return
    }
    const logKey = timestampedLogs[logIndex].logKey
    const existing = chatsByLogKey.get(logKey) || []
    existing.push(turn)
    chatsByLogKey.set(logKey, existing)
  })

  return { chatsByLogKey, unmappedChatTurns }
}

const InterviewProcessPage = () => {
  const { workspace } = useOutletContext<OutletCtx>()
  const { resultId } = useParams()
  const location = useLocation()
  const { push } = useToast()
  const state = location.state as ResultLocationState | null
  const [processDetail, setProcessDetail] = useState<CandidateInviteInterviewProcess | null>(null)
  const [loading, setLoading] = useState(false)
  const [error, setError] = useState<string | null>(null)
  const [collapsedLogKeys, setCollapsedLogKeys] = useState<Set<string>>(new Set())

  const queryTestId = useMemo(() => new URLSearchParams(location.search).get('testId') || '', [location.search])
  const resolvedTestId = state?.testId || state?.invite?.testId || queryTestId || ''
  const backToResultPath = resultId
    ? WORKSPACE_ROUTES.resultDetail(workspace.workspaceId, resultId)
    : WORKSPACE_ROUTES.results(workspace.workspaceId)
  const backSearch = resolvedTestId ? `?testId=${encodeURIComponent(resolvedTestId)}` : ''

  useEffect(() => {
    if (!workspace.workspaceId || !resolvedTestId || !resultId) return
    let active = true
    const loadInterviewProcess = async () => {
      setLoading(true)
      setError(null)
      try {
        const data = await workspaceApi.getCandidateInviteInterviewProcess(workspace.workspaceId, resolvedTestId, resultId)
        if (active) {
          setProcessDetail(data)
        }
      } catch (err: unknown) {
        const msg = err instanceof Error ? err.message : 'Failed to load interview process details'
        if (active) {
          setError(msg)
          push(msg, 'error')
        }
      } finally {
        if (active) setLoading(false)
      }
    }
    loadInterviewProcess()
    return () => {
      active = false
    }
  }, [workspace.workspaceId, resolvedTestId, resultId, push])

  useEffect(() => {
    // Default collapse state must always be expanded for a newly loaded interview process.
    setCollapsedLogKeys(new Set())
  }, [resolvedTestId, resultId, processDetail?.id])

  const problemLogs = processDetail?.problemLogs || []
  const chatHistory = processDetail?.chatHistory || []
  const criteriaEvaluations = processDetail?.criteriaEvaluations || []
  const candidateEmail = processDetail?.candidateEmail || state?.invite?.candidateEmail || 'Candidate'

  const criteriaByReferenceLog = useMemo(() => groupCriteriaByReferenceLog(criteriaEvaluations), [criteriaEvaluations])

  const unlinkedCriteriaEvaluations = useMemo(
    () => collectUnlinkedCriteriaEvaluations(criteriaEvaluations, problemLogs),
    [criteriaEvaluations, problemLogs],
  )

  const linkedCriteriaCount = useMemo(() => {
    let count = 0
    problemLogs.forEach((log) => {
      const logId = log.logId?.trim()
      if (!logId) return
      count += criteriaByReferenceLog.get(logId)?.length || 0
    })
    return count
  }, [criteriaByReferenceLog, problemLogs])

  const { chatsByLogKey, unmappedChatTurns } = useMemo(() => mapChatTurnsToLogs(problemLogs, chatHistory), [problemLogs, chatHistory])

  const status = normalizeCandidateInviteStatus(processDetail?.status || state?.invite?.status)

  return (
    <div className="panel">
      <div className="panel-header">
        <div>
          <div className="eyebrow">Results</div>
          <h2 style={{ margin: '6px 0' }}>Interview Process</h2>
          <p className="helper">
            {candidateEmail}
            {resultId ? ` - Invite ${resultId}` : ''}
          </p>
        </div>
        <div className="editor-actions">
          <Link className="button ghost small" to={`${backToResultPath}${backSearch}`} state={state}>
            Back to result
          </Link>
        </div>
      </div>

      {!resolvedTestId ? (
        <div className="subtle-card" style={{ marginTop: 12 }}>
          Missing test reference. Open this page from result details.
        </div>
      ) : null}

      {error ? (
        <div className="subtle-card" style={{ marginTop: 12 }}>
          {error}
        </div>
      ) : null}

      {loading && !processDetail ? (
        <div className="subtle-card" style={{ marginTop: 12 }}>
          <LoadingState message="Loading interview process..." variant="inline" />
        </div>
      ) : null}

      {processDetail ? (
        <div className="interview-process-grid">
          <section className="test-section">
            <SectionHeader
              title="Overview"
              description="Compact trace of interview decisions and conversation flow."
              right={<span className={getStatusChipClass(status)}>{getStatusLabel(status)}</span>}
            />
            <div className="process-overview-grid">
              <SummaryStatCard label="Problem logs" value={problemLogs.length} helper="Decision/action records" />
              <SummaryStatCard
                label="Criteria logs"
                value={criteriaEvaluations.length}
                helper={`${linkedCriteriaCount} linked to log turns`}
              />
              <SummaryStatCard label="Chat turns" value={chatHistory.length} helper="Captured conversation turns" />
            </div>
          </section>

          <section className="test-section">
            <SectionHeader
              title="Problem logs"
              description="Reasoning/action trail per turn, including emitted tool calls."
            />
            {problemLogs.length === 0 ? (
              <div className="subtle-card">No problem logs captured.</div>
            ) : (
              <div className="process-log-list">
                {problemLogs.map((log, index) => {
                  const logId = log.logId?.trim()
                  const logKey = buildLogKey(log.logId, index)
                  const linkedCriteriaEntries = logId ? criteriaByReferenceLog.get(logId) || [] : []
                  const mappedChatTurns = chatsByLogKey.get(logKey) || []
                  const isCollapsible = true
                  const isCollapsed = collapsedLogKeys.has(logKey)
                  const toggleCard = () => {
                    if (!isCollapsible) return
                    setCollapsedLogKeys((prev) => toggleLogKey(prev, logKey))
                  }
                  return (
                    <article
                      key={`${log.logId || 'log'}-${index}`}
                      className={`process-log-card${isCollapsible ? ' is-collapsible' : ''}`}
                      onClick={isCollapsible ? toggleCard : undefined}
                      role={isCollapsible ? 'button' : undefined}
                      tabIndex={isCollapsible ? 0 : undefined}
                      onKeyDown={
                        isCollapsible
                          ? (event) => {
                              if (event.key !== 'Enter' && event.key !== ' ') return
                              event.preventDefault()
                              toggleCard()
                            }
                          : undefined
                      }
                    >
                      <div className="process-log-head">
                        <div className="process-log-chip-row">
                          <span className="chip subtle">#{index + 1}</span>
                          <span className="chip subtle process-action-chip">{log.action || 'unknown_action'}</span>
                          {(log.toolCalls || []).map((tool, toolIndex) => (
                            <span key={`${tool.name}-${toolIndex}`} className="process-tool-inline">
                              {summarizeToolCall(tool.name, tool.arguments)}
                            </span>
                          ))}
                        </div>
                        <div className="process-log-right">
                          <span className="helper">{formatTimestamp(log.timestampUtc)}</span>
                          {isCollapsible ? <Icon className="process-log-toggle" name={isCollapsed ? 'chevron-down' : 'chevron-up'} /> : null}
                        </div>
                      </div>
                      <div className="process-log-reasoning">{log.reasoning || 'No reasoning provided.'}</div>
                      {linkedCriteriaEntries.length ? (
                        <div className="process-log-criteria">
                          <div className="eyebrow">Criteria signals</div>
                          <div className="process-criteria-list">
                            {linkedCriteriaEntries.map((entry, criteriaIndex) => (
                              <CriteriaSignalCard key={`${entry.criterionKey}-${criteriaIndex}`} entry={entry} />
                            ))}
                          </div>
                        </div>
                      ) : null}
                      {!isCollapsed && mappedChatTurns.length > 0 ? (
                        <>
                          <div className="process-log-chat-divider" />
                          <div className="process-log-chat-list">
                            {mappedChatTurns.map((turn, turnIndex) => (
                              <EmbeddedChatTurn
                                key={`${turn.timestampUtc || 'chat'}-${turn.speaker}-${turnIndex}`}
                                turn={turn}
                              />
                            ))}
                          </div>
                        </>
                      ) : null}
                    </article>
                  )
                })}
              </div>
            )}
          </section>

          {unlinkedCriteriaEvaluations.length > 0 ? (
            <section className="test-section">
              <SectionHeader
                title="Unlinked criteria signals"
                description="Entries that could not be attached to a visible log turn."
              />
              <div className="process-criteria-list">
                {unlinkedCriteriaEvaluations.map((entry, index) => (
                  <CriteriaSignalCard key={`${entry.criterionKey}-${index}`} entry={entry} unmatchedReference />
                ))}
              </div>
            </section>
          ) : null}

          {unmappedChatTurns.length > 0 ? (
            <section className="test-section">
              <SectionHeader
                title="Unmapped chat turns"
                description="Chat turns missing a usable timestamp. They cannot be attached to a specific log turn."
              />
              <div className="process-log-chat-list">
                {unmappedChatTurns.map((turn, index) => (
                  <EmbeddedChatTurn key={`${turn.timestampUtc || 'unmapped'}-${turn.speaker}-${index}`} turn={turn} />
                ))}
              </div>
            </section>
          ) : null}
        </div>
      ) : null}
    </div>
  )
}

export default InterviewProcessPage
