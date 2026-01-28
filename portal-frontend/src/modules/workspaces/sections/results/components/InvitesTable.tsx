import { useEffect, useMemo, useState } from 'react'
import { CandidateInvite, PaginatedCandidateInvites, WorkspaceMembership, workspaceApi } from '@modules/workspaces/api'
import { PERMISSIONS } from '@consts/permissions'
import { hasPermission } from '@modules/workspaces/permissions'
import Table, { Column } from '@ui/components/table'
import { FilterHeader, toggleFilter } from '@ui/components/table/filters'
import Pagination from '@ui/components/Pagination'
import Icon from '@ui/components/Icon'
import IconButton from '@ui/components/IconButton'
import ConfirmDialog from '@ui/components/ConfirmDialog'
import { useToast } from '@ui/components/ToastContext'

type Props = {
  workspaceId: string
  testId: string
  workspace: WorkspaceMembership
}

const STATUS_OPTIONS = [
  { label: 'Pending', value: 'pending' },
  { label: 'Sent', value: 'sent' },
  { label: 'In Progress', value: 'in_progress' },
  { label: 'Evaluating', value: 'evaluating' },
  { label: 'Finished', value: 'finished' },
  { label: 'Failed', value: 'failed' },
  { label: 'Cancelled', value: 'cancelled' },
]

const InvitesTable = ({ workspaceId, testId, workspace }: Props) => {
  const [page, setPage] = useState(1)
  const pageSize = 20
  const [data, setData] = useState<PaginatedCandidateInvites | null>(null)
  const [loading, setLoading] = useState(false)
  const [statusFilters, setStatusFilters] = useState<string[]>([])
  const [sortKey, setSortKey] = useState<'candidateEmail' | 'status' | 'createdAt'>('createdAt')
  const [sortDir, setSortDir] = useState<'asc' | 'desc'>('desc')
  const [pendingCancel, setPendingCancel] = useState<CandidateInvite | null>(null)
  const [cancelling, setCancelling] = useState(false)
  const { push } = useToast()

  const canManage = useMemo(() => hasPermission(workspace.role, PERMISSIONS.TEST_MANAGE), [workspace.role])

  useEffect(() => {
    if (!workspaceId || !testId) return
    setLoading(true)
    workspaceApi
      .listCandidateInvites(workspaceId, testId, page, pageSize, {
        statuses: statusFilters.length > 0 ? statusFilters : undefined,
        sortBy: sortKey,
        sortDir,
      })
      .then((res) => setData(res))
      .catch((err: unknown) => {
        const msg = err instanceof Error ? err.message : 'Failed to load invites'
        push(msg, 'error')
      })
      .finally(() => setLoading(false))
  }, [workspaceId, testId, page, statusFilters, sortKey, sortDir, push])

  const invites = data?.items ?? []
  const totalPages = data?.totalPages ?? 0

  const handleSort = (key: string) => {
    if (key === sortKey) {
      setSortDir((dir) => (dir === 'asc' ? 'desc' : 'asc'))
    } else {
      const defaultDir = key === 'createdAt' ? 'desc' : 'asc'
      setSortKey(key as typeof sortKey)
      setSortDir(defaultDir)
    }
    setPage(1)
  }

  const handleStatusFilterChange = (val: string) => {
    toggleFilter(val, statusFilters, setStatusFilters)
    setPage(1)
  }

  const getStatusChipClass = (status: string) => {
    switch (status) {
      case 'finished':
        return 'chip'
      case 'in_progress':
        return 'chip'
      case 'evaluating':
        return 'chip'
      case 'failed':
        return 'chip subtle'
      case 'cancelled':
        return 'chip subtle'
      case 'sent':
        return 'chip'
      default:
        return 'chip subtle'
    }
  }

  const getStatusLabel = (status: string) => {
    switch (status) {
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

  const handleCancel = async () => {
    if (!pendingCancel) return
    setCancelling(true)
    try {
      const updated = await workspaceApi.cancelCandidateInvite(workspaceId, testId, pendingCancel.id)
      if (data) {
        setData({
          ...data,
          items: data.items.map((inv) => (inv.id === updated.id ? updated : inv)),
        })
      }
      push('Invite cancelled successfully', 'success')
      setPendingCancel(null)
    } catch (err: unknown) {
      const msg = err instanceof Error ? err.message : 'Failed to cancel invite'
      push(msg, 'error')
    } finally {
      setCancelling(false)
    }
  }

  const canCancel = (invite: CandidateInvite) => {
    return canManage && invite.status !== 'cancelled' && invite.status !== 'finished'
  }

  const getOverallScore = (invite: CandidateInvite) => {
    if (!invite.result) return null
    if (typeof invite.result.overall_score === 'number') return invite.result.overall_score
    const criteria = invite.result.criteria
    if (!criteria || criteria.length === 0) return null
    const values = criteria.map((c) => c.score).filter((val) => typeof val === 'number') as number[]
    if (values.length === 0) return null
    const total = values.reduce((sum, val) => sum + val, 0)
    return total / values.length
  }

  const renderStars = (score: number) => {
    const clamped = Math.max(0, Math.min(5, score))
    const filled = Math.round(clamped)
    const stars = Array.from({ length: 5 }).map((_, idx) => (idx < filled ? '★' : '☆')).join('')
    return (
      <span className="helper" title={`${clamped.toFixed(1)}/5.0`}>
        {stars}
      </span>
    )
  }

  const columns: Column<CandidateInvite>[] = useMemo(() => [
    {
      key: 'no',
      label: 'No',
      align: 'right',
      width: '60px',
      render: (row) => {
        const index = invites.findIndex((inv) => inv.id === row.id)
        const rowNumber = index >= 0 ? (page - 1) * pageSize + index + 1 : 0
        return <span className="helper">{rowNumber}</span>
      },
      },
      {
        key: 'candidateEmail',
        label: 'Email',
        sortable: true,
      },
      {
        key: 'result',
        label: 'Result',
        render: (row) => {
          if (row.status !== 'finished') {
            return <span className="helper">—</span>
          }
          const score = getOverallScore(row)
          if (score === null || Number.isNaN(score)) {
            return <span className="helper">—</span>
          }
          return renderStars(score)
        },
      },
      {
        key: 'status',
        label: (
        <FilterHeader
          title="Status"
          options={STATUS_OPTIONS}
          selected={statusFilters}
          onToggle={handleStatusFilterChange}
        />
        ),
        render: (row) => <span className={getStatusChipClass(row.status)}>{getStatusLabel(row.status)}</span>,
      },
      {
        key: 'createdAt',
        label: 'Created',
        sortable: true,
        render: (row) => new Date(row.createdAt * 1000).toLocaleDateString(),
      },
      {
        key: 'actions',
        label: '',
        align: 'right',
        width: '60px',
        render: (row) => (
          <div className="table-actions" onClick={(event) => event.stopPropagation()} style={{ display: 'flex', alignItems: 'center', justifyContent: 'flex-end', minWidth: '32px' }}>
            {canCancel(row) ? (
              <IconButton
                icon={<Icon name="cancel" />}
                label="Cancel invite"
                variant="ghost"
                className="icon-button-plain"
                onClick={() => setPendingCancel(row)}
              />
            ) : null}
          </div>
        ),
      },
    ], [page, pageSize, invites, statusFilters])

  return (
    <div className="panel">
      <div className="panel-header">
        <div>
          <div className="eyebrow">Results</div>
          <h2 style={{ margin: '6px 2px' }}>Candidate Invites</h2>
        </div>
      </div>

      <Table
        columns={columns}
        rows={invites}
        loading={loading}
        emptyMessage="No invites found for this test."
        sortKey={sortKey}
        sortDir={sortDir}
        onSort={handleSort}
      />

      <Pagination
        page={page}
        totalPages={totalPages || 1}
        onPrev={() => setPage((p) => Math.max(1, p - 1))}
        onNext={() => setPage((p) => (totalPages && p < totalPages ? p + 1 : p))}
      />

      <ConfirmDialog
        open={pendingCancel !== null}
        title="Cancel invite?"
        description={`Are you sure you want to cancel the invite for ${pendingCancel?.candidateEmail}? This action cannot be undone.`}
        primaryLabel="Yes"
        secondaryLabel="No"
        cancelLabel=""
        primaryVariant="danger"
        onPrimary={handleCancel}
        onSecondary={() => setPendingCancel(null)}
        onClose={() => setPendingCancel(null)}
        primaryDisabled={cancelling}
        secondaryDisabled={cancelling}
      />
    </div>
  )
}

export default InvitesTable
