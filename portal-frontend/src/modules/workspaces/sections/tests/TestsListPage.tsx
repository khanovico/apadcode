import { useEffect, useMemo, useRef, useState } from 'react'
import { Link, useNavigate, useOutletContext } from 'react-router-dom'
import { PERMISSIONS } from '@consts/permissions'
import { WORKSPACE_ROUTES } from '@consts/routePaths'
import { PaginatedTests, TestConfig, TestSortKey, TestTemplate, WorkspaceMembership, workspaceApi } from '@modules/workspaces/api'
import { hasPermission as hasRolePermission } from '@modules/workspaces/permissions'
import Icon from '@ui/components/Icon'
import Button from '@ui/components/Button'
import IconButton from '@ui/components/IconButton'
import Pagination from '@ui/components/Pagination'
import Table, { Column } from '@ui/components/table'
import { useToast } from '@ui/components/ToastContext'
import ConfirmDialog from '@ui/components/ConfirmDialog'
import { FilterHeader, toggleFilter } from '@ui/components/table/filters'

type OutletCtx = { workspace: WorkspaceMembership }

const STATUS_OPTIONS = [
  { label: 'Public', value: 'public' },
  { label: 'Draft', value: 'draft' },
]

const TestsListPage = () => {
  const { workspace } = useOutletContext<OutletCtx>()
  const navigate = useNavigate()
  const [data, setData] = useState<PaginatedTests | null>(null)
  const [config, setConfig] = useState<TestConfig | null>(null)
  const [page, setPage] = useState(1)
  const pageSize = 10
  const [loading, setLoading] = useState(false)
  const [searchInput, setSearchInput] = useState('')
  const [search, setSearch] = useState('')
  const [trackFilters, setTrackFilters] = useState<string[]>([])
  const [statusFilters, setStatusFilters] = useState<string[]>([])
  const [sortKey, setSortKey] = useState<TestSortKey>('updatedAt')
  const [sortDir, setSortDir] = useState<'asc' | 'desc'>('desc')
  const [checkingDeleteTestId, setCheckingDeleteTestId] = useState<string | null>(null)
  const [pendingDelete, setPendingDelete] = useState<TestTemplate | null>(null)
  const [deleting, setDeleting] = useState(false)
  const [publishingTestId, setPublishingTestId] = useState<string | null>(null)
  const [refreshTick, setRefreshTick] = useState(0)
  const { push } = useToast()
  const canEdit = useMemo(() => hasRolePermission(workspace.role, PERMISSIONS.TEST_EDIT), [workspace.role])
  const canManage = useMemo(() => hasRolePermission(workspace.role, PERMISSIONS.TEST_MANAGE), [workspace.role])
  const toastRef = useRef(push)

  useEffect(() => {
    toastRef.current = push
  }, [push])

  useEffect(() => {
    if (!workspace.workspaceId) return
    workspaceApi
      .getTestConfig(workspace.workspaceId)
      .then((res) => setConfig(res))
      .catch((err: unknown) => {
        const msg = err instanceof Error ? err.message : 'Failed to load test config'
        toastRef.current(msg, 'error')
      })
  }, [workspace.workspaceId])

  useEffect(() => {
    if (!workspace.workspaceId) return
    setLoading(true)
    workspaceApi
      .listTests(workspace.workspaceId, page, pageSize, {
        search,
        tracks: trackFilters,
        statuses: statusFilters,
        sortBy: sortKey,
        sortDir,
      })
      .then((res) => setData(res))
      .catch((err: unknown) => {
        const msg = err instanceof Error ? err.message : 'Failed to load tests'
        toastRef.current(msg, 'error')
      })
      .finally(() => setLoading(false))
  }, [workspace.workspaceId, page, pageSize, search, trackFilters, statusFilters, sortKey, sortDir, refreshTick])

  const trackOptions = useMemo(
    () => (config?.tracks || []).map((track) => ({ label: track.name, value: track.id })),
    [config],
  )

  const trackLookup = useMemo(() => {
    return new Map((config?.tracks || []).map((track) => [track.id, track.name]))
  }, [config])

  const handlePublish = async (test: TestTemplate) => {
    if (!workspace.workspaceId) return
    setPublishingTestId(test.id)
    try {
      await workspaceApi.saveTest(workspace.workspaceId, {
        id: test.id,
        name: test.name,
        description: test.description,
        tags: test.tags,
        track: test.track,
        status: 'public',
        problemIds: test.problemIds,
        aiVoice: test.aiVoice,
        instructions: test.instructions,
        scoringAgenda: test.scoringAgenda,
        scoringCriteria: test.scoringCriteria,
        allowInterviewerResults: test.allowInterviewerResults,
      })
      toastRef.current('Test published', 'success')
      setRefreshTick((tick) => tick + 1)
    } catch (err: unknown) {
      const msg = err instanceof Error ? err.message : 'Failed to publish test'
      toastRef.current(msg, 'error')
    } finally {
      setPublishingTestId((current) => (current === test.id ? null : current))
    }
  }

  const handleRequestDelete = async (test: TestTemplate) => {
    if (!workspace.workspaceId) return
    setCheckingDeleteTestId(test.id)
    try {
      const guard = await workspaceApi.getTestDeleteGuard(workspace.workspaceId, test.id)
      if (!guard.canDelete) {
        toastRef.current(guard.message || 'Cannot delete test while candidates are pending', 'error')
        return
      }
      setPendingDelete(test)
    } catch (err: unknown) {
      const msg = err instanceof Error ? err.message : 'Failed to check delete guard'
      toastRef.current(msg, 'error')
    } finally {
      setCheckingDeleteTestId((current) => (current === test.id ? null : current))
    }
  }

  const columns: Column<TestTemplate>[] = [
    { key: 'name', label: 'Name', sortable: true },
    {
      key: 'track',
      label: (
        <FilterHeader
          title="Track"
          options={trackOptions}
          selected={trackFilters}
          onToggle={(val) => toggleFilter(val, trackFilters, setTrackFilters)}
        />
      ),
      render: (row) => <span className="chip subtle">{trackLookup.get(row.track) || row.track}</span>,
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
      render: (row) => (
        <span className={`chip ${row.status === 'public' ? '' : 'subtle'}`}>
          {row.status === 'public' ? 'Public' : 'Draft'}
        </span>
      ),
    },
    {
      key: 'problemIds',
      label: 'Problems',
      render: (row) => row.problemIds?.length || 0,
    },
    {
      key: 'updatedAt',
      label: 'Updated',
      sortable: true,
      render: (row) => new Date(row.updatedAt * 1000).toLocaleDateString(),
    },
    {
      key: 'actions',
      label: '',
      align: 'right',
      render: (row) => (
        <div className="table-actions" onClick={(event) => event.stopPropagation()}>
          {checkingDeleteTestId === row.id ? <span className="helper">Checking…</span> : null}
          {canEdit && row.status !== 'public' ? (
            <IconButton
              icon={<Icon name="play" />}
              label={publishingTestId === row.id ? 'Publishing test' : 'Publish test'}
              variant="ghost"
              className="icon-button-plain table-action-icon"
              disabled={Boolean(publishingTestId)}
              onClick={() => {
                void handlePublish(row)
              }}
            />
          ) : null}
          {canManage ? (
            <IconButton
              icon={<Icon name="invite" />}
              label={
                row.status === 'public'
                  ? 'Invite to test'
                  : 'Invite to test (tests should be published to send invites)'
              }
              variant="ghost"
              className="icon-button-plain table-action-icon"
              disabled={row.status !== 'public'}
              onClick={() => navigate(WORKSPACE_ROUTES.testInvite(workspace.workspaceId, row.id))}
            />
          ) : null}
          {canEdit ? (
            <IconButton
              icon={<Icon name="trash" />}
              label={checkingDeleteTestId === row.id ? 'Checking delete guard' : 'Delete test'}
              variant="ghost"
              className="icon-button-plain table-action-icon"
              disabled={deleting || Boolean(checkingDeleteTestId)}
              onClick={() => {
                void handleRequestDelete(row)
              }}
            />
          ) : null}
        </div>
      ),
    },
  ]

  const handleSort = (key: string) => {
    if (key === sortKey) {
      setSortDir((dir) => (dir === 'asc' ? 'desc' : 'asc'))
    } else {
      const defaultDir = key === 'updatedAt' ? 'desc' : 'asc'
      setSortKey(key as TestSortKey)
      setSortDir(defaultDir)
    }
    setPage(1)
  }

  return (
    <div className="panel">
      <div className="panel-header">
        <div>
          <div className="eyebrow">Tests</div>
          <h2 style={{ margin: '6px 0' }}>Interview templates</h2>
          <p className="helper">Combine problems with settings to reuse in invites.</p>
        </div>
      </div>

      <div className="table-toolbar">
        <div className="table-search">
          <input
            type="search"
            placeholder="Search tests"
            value={searchInput}
            onChange={(event) => setSearchInput(event.target.value)}
            onKeyDown={(event) => {
              if (event.key === 'Enter') {
                setSearch(searchInput)
                setPage(1)
              }
            }}
          />
          <Button
            variant="primary"
            className="small"
            style={{ marginLeft: 8 }}
            disabled={searchInput === search}
            onClick={() => {
              setSearch(searchInput)
              setPage(1)
            }}
          >
            Search
          </Button>
        </div>
        {canEdit ? (
          <Link className="button primary small" to={`${WORKSPACE_ROUTES.tests(workspace.workspaceId)}/new`}>
            New test
          </Link>
        ) : null}
      </div>

      <Table
        columns={columns}
        rows={data?.items || []}
        loading={loading}
        emptyMessage="No tests yet."
        onRowClick={(row) => navigate(`${WORKSPACE_ROUTES.tests(workspace.workspaceId)}/${row.id}`)}
        sortKey={sortKey}
        sortDir={sortDir}
        onSort={handleSort}
      />

      <Pagination
        page={page}
        totalPages={data?.totalPages || 1}
        onPrev={() => setPage((p) => Math.max(1, p - 1))}
        onNext={() => setPage((p) => ((data?.totalPages || 1) > p ? p + 1 : p))}
      />
      <ConfirmDialog
        open={!!pendingDelete}
        title="Delete test template?"
        description={
          pendingDelete
            ? `This action is permanent and cannot be undone. "${pendingDelete.name}" will be removed forever.`
            : undefined
        }
        primaryLabel={deleting ? 'Deleting…' : 'Delete'}
        cancelLabel="Cancel"
        primaryVariant="danger"
        onClose={() => setPendingDelete(null)}
        primaryDisabled={deleting}
        onPrimary={async () => {
          if (!pendingDelete) return
          try {
            setDeleting(true)
            await workspaceApi.deleteTest(workspace.workspaceId, pendingDelete.id)
            toastRef.current('Test deleted', 'success')
            setPendingDelete(null)
            setRefreshTick((tick) => tick + 1)
          } catch (err: unknown) {
            const msg = err instanceof Error ? err.message : 'Failed to delete test'
            toastRef.current(msg, 'error')
          } finally {
            setDeleting(false)
          }
        }}
      />
    </div>
  )
}

export default TestsListPage
