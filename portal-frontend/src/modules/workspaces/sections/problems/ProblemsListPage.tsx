import { useEffect, useState } from 'react'
import { Link, useNavigate, useOutletContext } from 'react-router-dom'
import { WORKSPACE_ROUTES } from '@consts/routePaths'
import { workspaceApi, type PaginatedProblems, type Problem, type WorkspaceMembership } from '@modules/workspaces/api'
import Button from '@ui/components/Button'
import Checkbox from '@ui/components/Checkbox'
import Icon from '@ui/components/Icon'
import IconButton from '@ui/components/IconButton'
import Pagination from '@ui/components/Pagination'
import ConfirmDialog from '@ui/components/ConfirmDialog'
import Table, { type Column } from '@ui/components/table'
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
  const [publishingProblemId, setPublishingProblemId] = useState<string | null>(null)
  const [checkingDeleteProblemId, setCheckingDeleteProblemId] = useState<string | null>(null)
  const [pendingDelete, setPendingDelete] = useState<Problem | null>(null)
  const [deleting, setDeleting] = useState(false)
  const [reloadTick, setReloadTick] = useState(0)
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
  }, [workspace.workspaceId, page, search, difficultyFilters, statusFilters, sortKey, sortDir, showLatest, reloadTick])

  const handlePublish = async (problemId: string) => {
    if (!workspace.workspaceId) return
    setPublishingProblemId(problemId)
    try {
      await workspaceApi.publishProblem(workspace.workspaceId, problemId)
      push('Problem published', 'success')
      setReloadTick((tick) => tick + 1)
    } catch (err) {
      const msg = err instanceof Error ? err.message : 'Failed to publish problem'
      push(msg, 'error')
    } finally {
      setPublishingProblemId((current) => (current === problemId ? null : current))
    }
  }

  const handleRequestDelete = async (problemRow: Problem) => {
    if (!workspace.workspaceId) return
    setCheckingDeleteProblemId(problemRow.id)
    try {
      const guard = await workspaceApi.getProblemDeleteGuard(workspace.workspaceId, problemRow.id)
      if (!guard.canDelete) {
        push(guard.message || 'Cannot delete problem while candidates are pending', 'error')
        return
      }
      setPendingDelete(problemRow)
    } catch (err: unknown) {
      const msg = err instanceof Error ? err.message : 'Failed to check delete guard'
      push(msg, 'error')
    } finally {
      setCheckingDeleteProblemId((current) => (current === problemRow.id ? null : current))
    }
  }

  const columns: Column<Problem>[] = [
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
    {
      key: 'actions',
      label: 'Actions',
      align: 'right',
      width: '124px',
      render: (row) => (
        <span className="table-actions" onClick={(event) => event.stopPropagation()}>
          {checkingDeleteProblemId === row.id ? <span className="helper">Checking…</span> : null}
          {row.status === 'draft' ? (
            <IconButton
              icon={<Icon name="play" />}
              variant="ghost"
              className="icon-button-plain table-action-icon"
              disabled={Boolean(publishingProblemId)}
              label={publishingProblemId === row.id ? 'Publishing draft' : 'Publish draft'}
              onClick={() => {
                void handlePublish(row.id)
              }}
            />
          ) : null}
          <IconButton
            icon={<Icon name="trash" />}
            variant="ghost"
            className="icon-button-plain table-action-icon"
            disabled={deleting || Boolean(checkingDeleteProblemId)}
            label={checkingDeleteProblemId === row.id ? 'Checking delete guard' : 'Delete problem'}
            onClick={() => {
              void handleRequestDelete(row)
            }}
          />
        </span>
      ),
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
          <Link className="button primary small" to={WORKSPACE_ROUTES.problemsEditor(workspace.workspaceId)}>
            New problem
          </Link>
        </div>
      </div>
      <Table
        columns={columns}
        rows={data?.items || []}
        loading={loading}
        emptyMessage="No problems yet."
        onRowClick={(row) => navigate(WORKSPACE_ROUTES.problemsEditor(workspace.workspaceId, row.id))}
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
        title="Delete problem?"
        description={
          pendingDelete
            ? `This action is permanent and cannot be undone. "${pendingDelete.title}" will be removed forever.`
            : undefined
        }
        primaryLabel={deleting ? 'Deleting…' : 'Delete'}
        cancelLabel="Cancel"
        primaryVariant="danger"
        primaryDisabled={deleting}
        onClose={() => setPendingDelete(null)}
        onPrimary={async () => {
          if (!pendingDelete) return
          try {
            setDeleting(true)
            await workspaceApi.deleteProblem(workspace.workspaceId, pendingDelete.id)
            push('Problem deleted', 'success')
            setPendingDelete(null)
            setReloadTick((tick) => tick + 1)
          } catch (err: unknown) {
            const msg = err instanceof Error ? err.message : 'Failed to delete problem'
            push(msg, 'error')
          } finally {
            setDeleting(false)
          }
        }}
      />
    </div>
  )
}

export default ProblemsListPage
