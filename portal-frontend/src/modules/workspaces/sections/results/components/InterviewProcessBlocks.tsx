import type { ReactNode } from 'react'
import type { CandidateInviteCriteriaEvaluationLog, CandidateInviteProcessChatTurn } from '@modules/workspaces/api'

type SectionHeaderProps = {
  title: string
  description: string
  right?: ReactNode
}

export const SectionHeader = ({ title, description, right }: SectionHeaderProps) => (
  <div className="test-section-header">
    <div>
      <h3>{title}</h3>
      <p className="helper">{description}</p>
    </div>
    {right}
  </div>
)

type SummaryStatCardProps = {
  label: string
  value: number
  helper: string
}

export const SummaryStatCard = ({ label, value, helper }: SummaryStatCardProps) => (
  <div className="result-summary-card">
    <div className="eyebrow">{label}</div>
    <div className="result-score-value">{value}</div>
    <div className="helper">{helper}</div>
  </div>
)

type CriteriaSignalCardProps = {
  entry: CandidateInviteCriteriaEvaluationLog
  unmatchedReference?: boolean
}

export const CriteriaSignalCard = ({ entry, unmatchedReference }: CriteriaSignalCardProps) => (
  <div className="process-criteria-item">
    <div className="process-criteria-head">
      <strong>{entry.criterionKey}</strong>
      <span className="chip subtle">{entry.score.toFixed(2)}</span>
    </div>
    <div className="helper process-criteria-reason">{entry.reason || 'No reason provided.'}</div>
    {unmatchedReference && entry.referenceLog ? <div className="helper">Unmatched log reference</div> : null}
  </div>
)

const formatChatSpeaker = (speaker: string) => {
  const normalized = speaker.trim().toLowerCase()
  if (!normalized) return 'Unknown'
  if (normalized === 'candidate') return 'Candidate'
  if (normalized === 'interviewer') return 'Agent'
  if (normalized === 'system') return 'System'
  return normalized[0].toUpperCase() + normalized.slice(1)
}

type EmbeddedChatTurnProps = {
  turn: CandidateInviteProcessChatTurn
}

const formatChatTimestamp = (timestamp?: string) => {
  if (!timestamp) return '—'
  const parsed = new Date(timestamp)
  if (Number.isNaN(parsed.getTime())) return timestamp
  return parsed.toLocaleString()
}

export const EmbeddedChatTurn = ({ turn }: EmbeddedChatTurnProps) => (
  <div className="process-chat-turn">
    <span className="process-chat-speaker">{formatChatSpeaker(turn.speaker)}:</span>
    <span className="process-chat-text">{turn.text || '—'}</span>
    <span className="helper process-chat-time">{formatChatTimestamp(turn.timestampUtc)}</span>
  </div>
)
