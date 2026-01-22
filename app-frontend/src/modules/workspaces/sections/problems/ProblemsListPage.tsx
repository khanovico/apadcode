import { useEffect, useState } from 'react'
import { useOutletContext, Link } from 'react-router-dom'
import { WorkspaceMembership, PaginatedProblems, workspaceApi } from '../../api'
import Table, { Column } from '@ui/components/table'
import Pagination from '@ui/components/Pagination'
import Button from '@ui/components/Button'
import { useToast } from '@ui/components/ToastContext'
import { WORKSPACE_ROUTES } from '@consts/routePaths'

type OutletCtx = { workspace: WorkspaceMembership }

const ProblemsListPage = () => {
  const { workspace } = useOutletContext<OutletCtx>()
  const [data, setData] = useState<PaginatedProblems | null>(null)
  const [page, setPage] = useState(1)
  const [loading, setLoading] = useState(false)
  const [search, setSearch] = useState('')
  const [searchInput, setSearchInput] = useState('')
  const { push } = useToast()

  useEffect(() => {
    if (!workspace.workspaceId) return
    setLoading(true)
    workspaceApi
      .listProblems(workspace.workspaceId, page, 10, { search })
      .then((res) => setData(res))
      .catch((err: unknown) => {
        const msg = err instanceof Error ? err.message : 'Failed to load problems'
        push(msg, 'error')
      })
      .finally(() => setLoading(false))
  }, [workspace.workspaceId, page, search])

  const columns: Column<any>[] = [
    { key: 'title', label: 'Title' },
    {
      key: 'status',
      label: 'Status',
      render: (row) => <span className="chip subtle">{row.status === 'published' ? 'Published' : 'Draft'}</span>,
    },
    { key: 'difficulty', label: 'Difficulty' },
    { key: 'tags', label: 'Tags', render: (row) => row.tags?.join(', ') || '—' },
    { key: 'timeLimitMinutes', label: 'Time (min)' },
    { key: 'updatedAt', label: 'Updated', render: (row) => new Date(row.updatedAt * 1000).toLocaleDateString() },
  ]

  return (
    <div className="panel">
      <div className="panel-header">
        <div>
          <div className="eyebrow">Problems</div>
          <h2 style={{ margin: '6px 0' }}>Problem bank</h2>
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
          <Link className="button primary" to={WORKSPACE_ROUTES.problemsEditor(workspace.workspaceSlug)}>
            New problem
          </Link>
        </div>
      </div>
      <Table columns={columns} rows={data?.items || []} loading={loading} emptyMessage="No problems yet." />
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
