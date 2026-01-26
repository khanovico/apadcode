import { useEffect, useMemo, useState } from 'react'
import { CandidateInvite, workspaceApi } from '@modules/workspaces/api'
import Table, { Column } from '@ui/components/table'
import { FilterHeader, toggleFilter } from '@ui/components/table/filters'
import Icon from '@ui/components/Icon'
import IconButton from '@ui/components/IconButton'
import ConfirmDialog from '@ui/components/ConfirmDialog'
import { useToast } from '@ui/components/ToastContext'

type Props = {
  workspaceId: string
  testId: string
}

const STATUS_OPTIONS = [
  { label: 'Pending', value: 'pending' },
  { label: 'Sent', value: 'sent' },
  { label: 'Finished', value: 'finished' },
  { label: 'Failed', value: 'failed' },
  { label: 'Cancelled', value: 'cancelled' },
]

const InvitesTable = ({ workspaceId, testId }: Props) => {
  const [invites, setInvites] = useState<CandidateInvite[]>([])
  const [loading, setLoading] = useState(false)
  const [statusFilters, setStatusFilters] = useState<string[]>([])
  const [sortKey, setSortKey] = useState<'candidateEmail' | 'status' | 'createdAt'>('createdAt')
  const [sortDir, setSortDir] = useState<'asc' | 'desc'>('desc')
  const [pendingCancel, setPendingCancel] = useState<CandidateInvite | null>(null)
  const [cancelling, setCancelling] = useState(false)
  const { push } = useToast()

  useEffect(() => {
    if (!workspaceId || !testId) return
    setLoading(true)
    workspaceApi
      .listCandidateInvites(workspaceId, testId)
      .then((res) => setInvites(res))
      .catch((err: unknown) => {
        const msg = err instanceof Error ? err.message : 'Failed to load invites'
        push(msg, 'error')
      })
      .finally(() => setLoading(false))
  }, [workspaceId, testId, push])

  const filteredAndSortedInvites = useMemo(() => {
    let filtered = invites

    // Apply status filters
    if (statusFilters.length > 0) {
      filtered = filtered.filter((inv) => statusFilters.includes(inv.status))
    }

    // Apply sorting
    const sorted = [...filtered].sort((a, b) => {
      let aVal: string | number
      let bVal: string | number

      switch (sortKey) {
        case 'candidateEmail':
          aVal = a.candidateEmail.toLowerCase()
          bVal = b.candidateEmail.toLowerCase()
          break
        case 'status':
          aVal = a.status
          bVal = b.status
          break
        case 'createdAt':
          aVal = a.createdAt
          bVal = b.createdAt
          break
        default:
          return 0
      }

      if (aVal < bVal) return sortDir === 'asc' ? -1 : 1
      if (aVal > bVal) return sortDir === 'asc' ? 1 : -1
      return 0
    })

    return sorted
  }, [invites, statusFilters, sortKey, sortDir])

  const handleSort = (key: string) => {
    if (key === sortKey) {
      setSortDir((dir) => (dir === 'asc' ? 'desc' : 'asc'))
    } else {
      const defaultDir = key === 'createdAt' ? 'desc' : 'asc'
      setSortKey(key as typeof sortKey)
      setSortDir(defaultDir)
    }
  }

  const getStatusChipClass = (status: string) => {
    switch (status) {
      case 'finished':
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
      setInvites((prev) => prev.map((inv) => (inv.id === updated.id ? updated : inv)))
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
    return invite.status !== 'cancelled' && invite.status !== 'finished'
  }

  const columns: Column<CandidateInvite>[] = useMemo(() => [
    {
      key: 'no',
      label: 'No',
      align: 'right',
      width: '60px',
      render: (row) => {
        const index = filteredAndSortedInvites.findIndex((inv) => inv.id === row.id)
        return <span className="helper">{index >= 0 ? index + 1 : ''}</span>
      },
    },
      {
        key: 'candidateEmail',
        label: 'Email',
        sortable: true,
      },
      {
        key: 'status',
        label: (
          <FilterHeader
            title="Status"
            options={STATUS_OPTIONS}
            selected={statusFilters}
            onToggle={(val) => toggleFilter(val, statusFilters, setStatusFilters)}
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
          <div className="table-actions" onClick={(event) => event.stopPropagation()}>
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
    ], [filteredAndSortedInvites, statusFilters])

  return (
    <div className="panel">
      <div className="panel-header">
        <div>
          <div className="eyebrow">Results</div>
          <h2 style={{ margin: '6px 0' }}>Candidate Invites</h2>
          <p className="helper">View and manage candidate invites for this test.</p>
        </div>
      </div>

      <Table
        columns={columns}
        rows={filteredAndSortedInvites}
        loading={loading}
        emptyMessage="No invites found for this test."
        sortKey={sortKey}
        sortDir={sortDir}
        onSort={handleSort}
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

