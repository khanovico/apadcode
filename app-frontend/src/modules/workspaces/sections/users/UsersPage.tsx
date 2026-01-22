import { useEffect, useMemo, useState } from 'react'
import { useOutletContext } from 'react-router-dom'
import { workspaceApi, WorkspaceMembership, WorkspaceMember, PaginatedMembers } from '../../api'
import Drawer from '../../../../ui/components/Drawer'
import Button from '../../../../ui/components/Button'
import Table, { Column } from '../../../../ui/components/Table'
import Pagination from '../../../../ui/components/Pagination'
import Avatar from '../../../../ui/components/Avatar'

type OutletCtx = { workspace: WorkspaceMembership }

const UsersPage = () => {
  const { workspace } = useOutletContext<OutletCtx>()
  const [page, setPage] = useState(1)
  const pageSize = 10
  const [data, setData] = useState<PaginatedMembers | null>(null)
  const [loading, setLoading] = useState(false)
  const [error, setError] = useState('')
  const [selected, setSelected] = useState<WorkspaceMember | null>(null)

  const isPrivileged = useMemo(() => workspace.role === 'owner' || workspace.role === 'admin', [workspace.role])

  useEffect(() => {
    if (!workspace.workspaceId) return
    setLoading(true)
    setError('')
    workspaceApi
      .members(workspace.workspaceId, page, pageSize)
      .then((res) => setData(res))
      .catch((err: unknown) => {
        const msg = err instanceof Error ? err.message : 'Failed to load members'
        setError(msg)
      })
      .finally(() => setLoading(false))
  }, [workspace.workspaceId, page])

  const rows = data?.items ?? []
  const totalPages = data?.totalPages ?? 0

  const columns: Column<WorkspaceMember>[] = [
    { key: 'name', label: 'Name' },
    { key: 'email', label: 'Email' },
    { key: 'role', label: 'Role', render: (row) => <span className="chip">{row.role}</span> },
    { key: 'status', label: 'Status' },
    { key: 'joinedAt', label: 'Joined', render: (row) => new Date(row.joinedAt * 1000).toLocaleDateString() },
  ]

  return (
    <div className="panel">
      <div className="panel-header">
        <div>
          <div className="eyebrow">Users</div>
          <h2 style={{ margin: '6px 0' }}>Members of {workspace.workspaceName}</h2>
          <p className="helper">View workspace users. Click a row for details and actions.</p>
        </div>
      </div>

      <Table columns={columns} rows={rows} loading={loading} emptyMessage="No members yet." onRowClick={setSelected} />

      <Pagination
        page={page}
        totalPages={totalPages || 1}
        onPrev={() => setPage((p) => Math.max(1, p - 1))}
        onNext={() => setPage((p) => (totalPages && p < totalPages ? p + 1 : p))}
      />
      {error ? <div className="helper" style={{ color: '#ef4444' }}>{error}</div> : null}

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
              <Avatar name={selected.name} size="xl" />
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
