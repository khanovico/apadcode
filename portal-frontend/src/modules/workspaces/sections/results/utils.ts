import type { CandidateInvite, CandidateInviteResultCriterion } from '@modules/workspaces/api'

export const formatInviteDate = (timestamp: number) => {
  const date = new Date(timestamp * 1000)
  const month = String(date.getMonth() + 1).padStart(2, '0')
  const day = String(date.getDate()).padStart(2, '0')
  const year = String(date.getFullYear())
  const hour = String(date.getHours()).padStart(2, '0')
  const minute = String(date.getMinutes()).padStart(2, '0')
  return `${month}/${day}/${year} ${hour}:${minute}`
}

export const formatInviteDateOnly = (timestamp: number) => {
  const date = new Date(timestamp * 1000)
  const month = String(date.getMonth() + 1).padStart(2, '0')
  const day = String(date.getDate()).padStart(2, '0')
  const year = String(date.getFullYear())
  return `${month}/${day}/${year}`
}

export const getOverallScore = (invite: CandidateInvite) => {
  if (!invite.result) return null
  if (typeof invite.result.overall_score === 'number') return invite.result.overall_score
  const criteria = invite.result.criteria
  if (!criteria || criteria.length === 0) return null
  const values = criteria.map((criterion) => criterion.score).filter((val) => typeof val === 'number') as number[]
  if (values.length === 0) return null
  const total = values.reduce((sum, val) => sum + val, 0)
  return total / values.length
}

export const getStatusChipClass = (status: CandidateInvite['status']) => {
  switch (status) {
    case 'finished':
    case 'in_progress':
    case 'evaluating':
    case 'sent':
      return 'chip'
    case 'queued':
    case 'failed':
    case 'cancelled':
    case 'pending':
    default:
      return 'chip subtle'
  }
}

export const getStatusLabel = (status: CandidateInvite['status']) => {
  switch (status) {
    case 'queued':
      return 'Queued'
    case 'pending':
      return 'Pending'
    case 'sent':
      return 'Sent'
    case 'in_progress':
      return 'In Progress'
    case 'evaluating':
      return 'Evaluating'
    case 'finished':
      return 'Finished'
    case 'failed':
      return 'Failed'
    case 'cancelled':
      return 'Cancelled'
    default:
      return status
  }
}

export const getCriterionExplanation = (criterion: CandidateInviteResultCriterion) => {
  if (criterion.reason) return criterion.reason
  if (criterion.explanation) return criterion.explanation
  if (criterion.feedback) return criterion.feedback
  if (criterion.notes) return criterion.notes
  if (criterion.summary) return criterion.summary
  return ''
}
