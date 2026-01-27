import { useEffect, useMemo, useState } from 'react'
import { Link, useOutletContext } from 'react-router-dom'
import { PERMISSIONS } from '@consts/permissions'
import { WORKSPACE_ROUTES } from '@consts/routePaths'
import { hasPermission } from '@lib/permissions'
import { PaginatedMembers, WorkspaceMember, WorkspaceMembership, workspaceApi } from '@modules/workspaces/api'
import { FilterHeader, toggleFilter } from '@ui/components/table/filters'
import Table, { Column } from '@ui/components/table'
import Pagination from '@ui/components/Pagination'
import Avatar from '@ui/components/Avatar'
import Button from '@ui/components/Button'
import Drawer from '@ui/components/Drawer'
import { useToast } from '@ui/components/ToastContext'

type OutletCtx = { workspace: WorkspaceMembership }

const UsersPage = () => {
  const { workspace } = useOutletContext<OutletCtx>()
  const [page, setPage] = useState(1)
  const pageSize = 10
  const [data, setData] = useState<PaginatedMembers | null>(null)
  const [loading, setLoading] = useState(false)
  const [selected, setSelected] = useState<WorkspaceMember | null>(null)
  const [searchInput, setSearchInput] = useState('')
  const [search, setSearch] = useState('')
  const [roleFilters, setRoleFilters] = useState<string[]>([])
  const [statusFilters, setStatusFilters] = useState<string[]>([])
  const [sortKey, setSortKey] = useState<'name' | 'email' | 'joinedAt'>('name')
  const [sortDir, setSortDir] = useState<'asc' | 'desc'>('asc')
  const { push } = useToast()

  const isPrivileged = useMemo(() => workspace.role === 'owner' || workspace.role === 'admin', [workspace.role])
  const canInvite = useMemo(
    () => hasPermission(PERMISSIONS.MEMBER_INVITE, workspace.workspaceId),
    [workspace.workspaceId, workspace.role],
  )

  useEffect(() => {
    if (!workspace.workspaceId) return
    setLoading(true)
    workspaceApi
      .members(workspace.workspaceId, page, pageSize, {
        search: search || undefined,
        roles: roleFilters,
        statuses: statusFilters,
        sortBy: sortKey,
        sortDir,
      })
      .then((res) => setData(res))
      .catch((err: unknown) => {
        const msg = err instanceof Error ? err.message : 'Failed to load members'
        push(msg, 'error')
      })
      .finally(() => setLoading(false))
  }, [workspace.workspaceId, page, search, roleFilters, statusFilters, sortKey, sortDir])

  const rows = data?.items ?? []
  const totalPages = data?.totalPages ?? 0

  const columns: Column<WorkspaceMember>[] = [
    { key: 'name', label: 'Name', sortable: true },
    { key: 'email', label: 'Email', sortable: true },
    {
      key: 'role',
      label: (
        <FilterHeader
          title="Role"
          options={['owner', 'admin', 'member']}
          selected={roleFilters}
          onToggle={(val) => toggleFilter(val, roleFilters, setRoleFilters)}
        />
      ),
      render: (row) => <span className="chip">{row.role}</span>,
    },
    {
      key: 'status',
      label: (
        <FilterHeader
          title="Status"
          options={['active', 'invited']}
          selected={statusFilters}
          onToggle={(val) => toggleFilter(val, statusFilters, setStatusFilters)}
        />
      ),
      render: (row) => <span className="chip subtle">{row.status}</span>,
    },
    { key: 'joinedAt', label: 'Joined', sortable: true, render: (row) => new Date(row.joinedAt * 1000).toLocaleDateString() },
  ]

  const handleSort = (key: string) => {
    if (key === sortKey) {
      setSortDir((dir) => (dir === 'asc' ? 'desc' : 'asc'))
    } else {
      const defaultDir = key === 'joinedAt' ? 'desc' : 'asc'
      setSortKey(key as typeof sortKey)
      setSortDir(defaultDir)
    }
    setPage(1)
  }

  return (
    <div className="panel">
      <div className="panel-header">
        <div>
          <div className="eyebrow">Users</div>
          <h2 style={{ margin: '6px 0' }}>Members of {workspace.workspaceName}</h2>
          <p className="helper">View workspace users. Click a row for details and actions.</p>
        </div>
      </div>

      <div className="table-toolbar">
        <div className="table-search">
          <input
            type="search"
            placeholder="Search name or email"
            value={searchInput}
            onChange={(e) => {
              setSearchInput(e.target.value)
            }}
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
        {canInvite ? (
          <div style={{ marginLeft: 'auto' }}>
            <Link className="button primary" to={WORKSPACE_ROUTES.inviteMember(workspace.workspaceId)}>
              Invite new member
            </Link>
          </div>
        ) : null}
      </div>

      <Table
        columns={columns}
        rows={rows}
        loading={loading}
        emptyMessage="No members yet."
        onRowClick={setSelected}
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

      <Drawer
        title=""
        open={!!selected}
        onClose={() => setSelected(null)}
        actionsClassName="stacked pinned"
        actions={
          selected ? (
            <>
              {isPrivileged ? (
                <>
                  <Button variant="ghost">Change role</Button>
                  {selected.status === 'active' ? (
                    <Button variant="ghost">Deactivate</Button>
                  ) : (
                    <Button variant="ghost">Activate</Button>
                  )}
                  <Button variant="danger" className="full-span">
                    Remove
                  </Button>
                </>
              ) : null}
              <Button variant="ghost" className="full-span" onClick={() => setSelected(null)}>
                Close
              </Button>
            </>
          ) : null
        }
      >
        {selected ? (
          <>
            <div className="drawer-profile-hero">
              <Avatar name={selected.name} size="xl" imageUrl={selected.avatarUrl} />
              <div className="drawer-profile-name">{selected.name}</div>
              <div className="drawer-profile-email">{selected.email}</div>
              <div className="drawer-profile-tags">
                <span className="chip">{selected.role}</span>
                <span className="chip subtle">{selected.status}</span>
              </div>
            </div>
            <div className="meta-list" style={{ width: '100%' }}>
              <div>
                <div className="helper">Joined</div>
                <strong>{new Date(selected.joinedAt * 1000).toLocaleString()}</strong>
              </div>
            </div>
          </>
        ) : null}
      </Drawer>
    </div>
  )
}

export default UsersPage
