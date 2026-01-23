import { useEffect, useState } from 'react'
import { Link, useNavigate, useOutletContext } from 'react-router-dom'
import { WORKSPACE_ROUTES } from '@consts/routePaths'
import { PaginatedProblems, WorkspaceMembership, workspaceApi } from '@modules/workspaces/api'
import Button from '@ui/components/Button'
import Checkbox from '@ui/components/Checkbox'
import Pagination from '@ui/components/Pagination'
import Table, { Column } from '@ui/components/table'
import { FilterHeader, toggleFilter } from '@ui/components/table/filters'
import { useToast } from '@ui/components/ToastContext'

type OutletCtx = { workspace: WorkspaceMembership }

const ProblemsListPage = () => {
  const { workspace } = useOutletContext<OutletCtx>()
  const navigate = useNavigate()
  const [data, setData] = useState<PaginatedProblems | null>(null)
  const [page, setPage] = useState(1)
  const [loading, setLoading] = useState(false)
  const [search, setSearch] = useState('')
  const [searchInput, setSearchInput] = useState('')
  const [difficultyFilters, setDifficultyFilters] = useState<string[]>([])
  const [statusFilters, setStatusFilters] = useState<string[]>([])
  const [sortKey, setSortKey] = useState<'title' | 'updatedAt'>('updatedAt')
  const [sortDir, setSortDir] = useState<'asc' | 'desc'>('desc')
  const [showLatest, setShowLatest] = useState(true)
  const { push } = useToast()

  useEffect(() => {
    if (!workspace.workspaceId) return
    setLoading(true)
    workspaceApi
      .listProblems(workspace.workspaceId, page, 10, {
        search,
        difficulty: difficultyFilters,
        statuses: statusFilters,
        sortBy: sortKey,
        sortDir,
        latest: showLatest,
      })
      .then((res) => setData(res))
      .catch((err: unknown) => {
        const msg = err instanceof Error ? err.message : 'Failed to load problems'
        push(msg, 'error')
      })
      .finally(() => setLoading(false))
  }, [workspace.workspaceId, page, search, difficultyFilters, statusFilters, sortKey, sortDir, showLatest])

  const columns: Column<any>[] = [
    {
      key: 'title',
      label: 'Title',
      sortable: true,
      render: (row) => (showLatest ? row.title : `${row.title}.v${row.version || 1}`),
    },
    {
      key: 'status',
      label: (
        <FilterHeader
          title="Status"
          options={['draft', 'published']}
          selected={statusFilters}
          onToggle={(val) => toggleFilter(val, statusFilters, setStatusFilters)}
        />
      ),
      render: (row) => <span className="chip subtle">{row.status === 'published' ? 'Published' : 'Draft'}</span>,
    },
    {
      key: 'difficulty',
      label: (
        <FilterHeader
          title="Difficulty"
          options={['easy', 'medium', 'hard']}
          selected={difficultyFilters}
          onToggle={(val) => toggleFilter(val, difficultyFilters, setDifficultyFilters)}
        />
      ),
    },
    { key: 'tags', label: 'Tags', render: (row) => row.tags?.join(', ') || '—' },
    { key: 'timeLimitMinutes', label: 'Time (min)' },
    {
      key: 'updatedAt',
      label: 'Updated',
      sortable: true,
      render: (row) => new Date(row.updatedAt * 1000).toLocaleDateString(),
    },
  ]

  const handleSort = (key: string) => {
    if (key === sortKey) {
      setSortDir((dir) => (dir === 'asc' ? 'desc' : 'asc'))
    } else {
      const defaultDir = key === 'updatedAt' ? 'desc' : 'asc'
      setSortKey(key as typeof sortKey)
      setSortDir(defaultDir)
    }
    setPage(1)
  }

  return (
    <div className="panel">
      <div className="panel-header">
        <div className="panel-title">
          <div className="eyebrow">Problems</div>
          <div className="panel-title-row">
            <h2 style={{ margin: '6px 0' }}>Problem bank</h2>
            <Checkbox
              checked={showLatest}
              onChange={(e) => {
                setShowLatest(e.target.checked)
                setPage(1)
              }}
              label="Show only latest"
            />
          </div>
        </div>
        <div className="table-toolbar">
          <div className="table-search">
            <input
              type="search"
              placeholder="Search problems"
              value={searchInput}
              onChange={(e) => setSearchInput(e.target.value)}
              onKeyDown={(e) => {
                if (e.key === 'Enter') {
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
          <Link className="button primary small" to={WORKSPACE_ROUTES.problemsEditor(workspace.workspaceSlug)}>
            New problem
          </Link>
        </div>
      </div>
      <Table
        columns={columns}
        rows={data?.items || []}
        loading={loading}
        emptyMessage="No problems yet."
        onRowClick={(row) => navigate(WORKSPACE_ROUTES.problemsEditor(workspace.workspaceSlug, row.id))}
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

export default ProblemsListPage
