import { useEffect, useMemo, useRef, useState } from 'react'
import { useNavigate } from 'react-router-dom'
import { PERMISSIONS } from '@consts/permissions'
import { WORKSPACE_ROUTES } from '@consts/routePaths'
import { workspaceApi, type CandidateInvite, type PaginatedCandidateInvites, type WorkspaceMembership } from '@modules/workspaces/api'
import { hasPermission } from '@modules/workspaces/permissions'
import Button from '@ui/components/Button'
import ConfirmDialog from '@ui/components/ConfirmDialog'
import Icon from '@ui/components/Icon'
import IconButton from '@ui/components/IconButton'
import Pagination from '@ui/components/Pagination'
import StarRating from '@ui/components/StarRating'
import { useToast } from '@ui/components/ToastContext'
import Table, { Column } from '@ui/components/table'
import { FilterHeader, toggleFilter } from '@ui/components/table/filters'
import { formatInviteDateOnly, getOverallScore, getStatusChipClass, getStatusLabel } from '../utils'

type Props = {
  workspaceId: string
  testId: string
  testName?: string
  testStatus: 'draft' | 'public'
  initialState?: InvitesTableState
  workspace: WorkspaceMembership
}

const STATUS_OPTIONS = [
  { label: 'Queued', value: 'queued' },
  { label: 'Pending', value: 'pending' },
  { label: 'Sent', value: 'sent' },
  { label: 'In Progress', value: 'in_progress' },
  { label: 'Evaluating', value: 'evaluating' },
  { label: 'Finished', value: 'finished' },
  { label: 'Failed', value: 'failed' },
  { label: 'Cancelled', value: 'cancelled' },
]

export type InvitesTableState = {
  testId: string
  page: number
  statusFilters: string[]
  sortKey: 'candidateEmail' | 'status' | 'createdAt'
  sortDir: 'asc' | 'desc'
  data: PaginatedCandidateInvites | null
}

const InvitesTable = ({ workspaceId, testId, testName, testStatus, initialState, workspace }: Props) => {
  const hydratedState = initialState?.testId === testId ? initialState : null
  const [page, setPage] = useState(hydratedState?.page ?? 1)
  const pageSize = 20
  const [data, setData] = useState<PaginatedCandidateInvites | null>(hydratedState?.data ?? null)
  const [loading, setLoading] = useState(false)
  const [statusFilters, setStatusFilters] = useState<string[]>(hydratedState?.statusFilters ?? [])
  const [sortKey, setSortKey] = useState<'candidateEmail' | 'status' | 'createdAt'>(hydratedState?.sortKey ?? 'createdAt')
  const [sortDir, setSortDir] = useState<'asc' | 'desc'>(hydratedState?.sortDir ?? 'desc')
  const [pendingCancel, setPendingCancel] = useState<CandidateInvite | null>(null)
  const [cancelling, setCancelling] = useState(false)
  const { push } = useToast()
  const navigate = useNavigate()
  const skipInitialFetchRef = useRef(Boolean(hydratedState?.data))

  const canManage = useMemo(() => hasPermission(workspace.role, PERMISSIONS.TEST_MANAGE), [workspace.role])
  const canInviteCandidates = testStatus === 'public'
  const inviteLabel = canInviteCandidates
    ? 'Invite Candidate'
    : 'Invite Candidate (tests should be published to send invites)'

  useEffect(() => {
    if (!workspaceId || !testId) return
    if (skipInitialFetchRef.current) {
      skipInitialFetchRef.current = false
      return
    }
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

  const getDecision = (invite: CandidateInvite): 'Pass' | 'Reject' | null => {
    const rawResult = invite.result as unknown as
      | {
          metadata?: { ai_decision?: unknown }
          ai_decision?: unknown
          decision?: unknown
        }
      | undefined
    const rawDecision = rawResult?.ai_decision || rawResult?.decision || rawResult?.metadata?.ai_decision
    if (typeof rawDecision !== 'string') return null
    const normalized = rawDecision.trim().toUpperCase()
    if (normalized === 'PASS') return 'Pass'
    if (normalized === 'REJECT') return 'Reject'
    return null
  }

  const columns: Column<CandidateInvite>[] = useMemo(
    () => [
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
          return <StarRating value={score} />
        },
      },
      {
        key: 'status',
        width: '160px',
        label: (
          <FilterHeader
            title="Status"
            options={STATUS_OPTIONS}
            selected={statusFilters}
            onToggle={handleStatusFilterChange}
          />
        ),
        render: (row) => <span className={`${getStatusChipClass(row.status)} results-status-chip`}>{getStatusLabel(row.status)}</span>,
      },
      {
        key: 'createdAt',
        label: 'Invited',
        sortable: true,
        render: (row) => formatInviteDateOnly(row.createdAt),
      },
      {
        key: 'finishedAt',
        label: 'Finished',
        render: (row) => (row.status === 'finished' ? formatInviteDateOnly(row.updatedAt) : <span className="helper">—</span>),
      },
      {
        key: 'decision',
        label: 'Decision',
        width: '120px',
        render: (row) => {
          const decision = getDecision(row)
          if (!decision) return <span className="helper">—</span>
          return <span className={`chip decision-chip ${decision === 'Pass' ? 'pass' : 'reject'}`}>{decision}</span>
        },
      },
      {
        key: 'actions',
        label: '',
        align: 'right',
        width: '60px',
        render: (row) => (
          <div
            className="table-actions"
            onClick={(event) => event.stopPropagation()}
            style={{ display: 'flex', alignItems: 'center', justifyContent: 'flex-end', minWidth: '32px' }}
          >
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
    ],
    [page, pageSize, invites, statusFilters, canManage],
  )

  const handleRowClick = (row: CandidateInvite) => {
    const resultPath = `${WORKSPACE_ROUTES.results(workspaceId)}/${row.id}?testId=${encodeURIComponent(testId)}`
    navigate(resultPath, {
      state: {
        invite: row,
        testId,
        testName,
        listState: {
          selectedTestId: testId,
          invitesState: {
            testId,
            page,
            statusFilters,
            sortKey,
            sortDir,
            data,
          },
        },
      },
    })
  }

  return (
    <div className="panel results-invites-panel">
      <div className="panel-header">
        <div>
          <div className="eyebrow">Results</div>
          <h2 style={{ margin: '6px 2px' }}>Candidate Invites</h2>
        </div>
        {canManage ? (
          <div className="results-invites-header-actions">
            <span title={inviteLabel}>
              <Button
                variant="success"
                className="small"
                disabled={!canInviteCandidates}
                onClick={() => navigate(WORKSPACE_ROUTES.testInvite(workspaceId, testId))}
              >
                Invite Candidate
              </Button>
            </span>
          </div>
        ) : null}
      </div>

      <div className="results-invites-table-region">
        <Table
          columns={columns}
          rows={invites}
          loading={loading}
          emptyMessage="No invites found for this test."
          onRowClick={handleRowClick}
          sortKey={sortKey}
          sortDir={sortDir}
          onSort={handleSort}
        />
      </div>

      <div className="results-invites-bottom">
        <Pagination
          page={page}
          totalPages={totalPages || 1}
          onPrev={() => setPage((p) => Math.max(1, p - 1))}
          onNext={() => setPage((p) => (totalPages && p < totalPages ? p + 1 : p))}
        />
        {canManage ? (
          <div className="results-invites-footer-actions">
            <span title={inviteLabel}>
              <Button
                variant="success"
                className="small"
                disabled={!canInviteCandidates}
                onClick={() => navigate(WORKSPACE_ROUTES.testInvite(workspaceId, testId))}
              >
                Invite Candidate
              </Button>
            </span>
          </div>
        ) : null}
      </div>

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
