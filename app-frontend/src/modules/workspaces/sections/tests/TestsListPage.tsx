import { useEffect, useMemo, useRef, useState } from 'react'
import { Link, useNavigate, useOutletContext } from 'react-router-dom'
import { PERMISSIONS } from '@consts/permissions'
import { WORKSPACE_ROUTES } from '@consts/routePaths'
import { PaginatedTests, TestConfig, TestSortKey, TestTemplate, WorkspaceMembership, workspaceApi } from '@modules/workspaces/api'
import { hasPermission as hasRolePermission } from '@modules/workspaces/permissions'
import Button from '@ui/components/Button'
import Pagination from '@ui/components/Pagination'
import Table, { Column } from '@ui/components/table'
import { FilterHeader, toggleFilter } from '@ui/components/table/filters'
import { useToast } from '@ui/components/ToastContext'

type OutletCtx = { workspace: WorkspaceMembership }

const STATUS_OPTIONS = ['active', 'draft']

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
  const { push } = useToast()
  const canEdit = useMemo(() => hasRolePermission(workspace.role, PERMISSIONS.TEST_EDIT), [workspace.role])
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
  }, [workspace.workspaceId, page, pageSize, search, trackFilters, statusFilters, sortKey, sortDir])

  const trackOptions = useMemo(
    () => (config?.tracks || []).map((track) => ({ label: track.name, value: track.id })),
    [config],
  )

  const trackLookup = useMemo(() => {
    return new Map((config?.tracks || []).map((track) => [track.id, track.name]))
  }, [config])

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
        <span className={`chip ${row.status === 'active' ? '' : 'subtle'}`}>{row.status}</span>
      ),
    },
    { key: 'problemCount', label: 'Problems', sortable: true },
    {
      key: 'durationMinutes',
      label: 'Duration',
      sortable: true,
      render: (row) => `${row.durationMinutes} min`,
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
          <Link className="button ghost small" to={`${WORKSPACE_ROUTES.tests(workspace.workspaceSlug)}/${row.id}`}>
            {canEdit ? 'Edit' : 'View'}
          </Link>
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
          <Link className="button primary small" to={`${WORKSPACE_ROUTES.tests(workspace.workspaceSlug)}/new`}>
            New test
          </Link>
        ) : null}
      </div>

      <Table
        columns={columns}
        rows={data?.items || []}
        loading={loading}
        emptyMessage="No tests yet."
        onRowClick={(row) => navigate(`${WORKSPACE_ROUTES.tests(workspace.workspaceSlug)}/${row.id}`)}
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
    </div>
  )
}

export default TestsListPage
