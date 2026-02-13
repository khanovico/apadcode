import { useEffect, useMemo, useState } from 'react'
import { Link, useOutletContext } from 'react-router-dom'
import { PERMISSIONS } from '@consts/permissions'
import { WORKSPACE_ROUTES } from '@consts/routePaths'
import { hasPermission } from '@modules/workspaces/permissions'
import { PaginatedMembers, WorkspaceMember, WorkspaceMembership, workspaceApi } from '@modules/workspaces/api'
import Dropdown from '@ui/components/Dropdown'
import ConfirmDialog from '@ui/components/ConfirmDialog'
import { FilterHeader, toggleFilter } from '@ui/components/table/filters'
import Table, { Column } from '@ui/components/table'
import Pagination from '@ui/components/Pagination'
import Avatar from '@ui/components/Avatar'
import Button from '@ui/components/Button'
import Drawer from '@ui/components/Drawer'
import { useToast } from '@ui/components/ToastContext'

type OutletCtx = { workspace: WorkspaceMembership }
const formatRoleLabel = (role: string) => `${role.charAt(0).toUpperCase()}${role.slice(1)}`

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
  const [actionLoading, setActionLoading] = useState<'role' | 'status' | 'remove' | null>(null)
  const [confirmAction, setConfirmAction] = useState<'status' | 'remove' | null>(null)
  const [assignableRoles, setAssignableRoles] = useState<string[]>([])
  const [selectedRole, setSelectedRole] = useState('')
  const [refreshTick, setRefreshTick] = useState(0)
  const { push } = useToast()

  const canManageMembers = useMemo(() => hasPermission(workspace.role, PERMISSIONS.MEMBER_REMOVE), [workspace.role])
  const canInvite = useMemo(() => hasPermission(workspace.role, PERMISSIONS.MEMBER_INVITE), [workspace.role])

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
  }, [workspace.workspaceId, page, search, roleFilters, statusFilters, sortKey, sortDir, refreshTick])

  useEffect(() => {
    if (!workspace.workspaceId || !canManageMembers) {
      setAssignableRoles([])
      return
    }
    workspaceApi
      .memberRoles(workspace.workspaceId)
      .then((res) => setAssignableRoles(res.assignableRoles))
      .catch((err: unknown) => {
        const msg = err instanceof Error ? err.message : 'Failed to load roles'
        push(msg, 'error')
      })
  }, [workspace.workspaceId, canManageMembers, push])

  useEffect(() => {
    setSelectedRole(selected?.role ?? '')
  }, [selected?.id, selected?.role])

  const rows = data?.items ?? []
  const totalPages = data?.totalPages ?? 0
  const roleFilterOptions = useMemo(() => {
    const allRoles = ['owner', ...assignableRoles, ...rows.map((member) => member.role)]
    return [...new Set(allRoles.filter(Boolean))].sort((a, b) => a.localeCompare(b))
  }, [assignableRoles, rows])
  const roleOptions = useMemo(() => {
    const options = [...assignableRoles]
    if (selected?.role && !options.includes(selected.role)) {
      options.unshift(selected.role)
    }
    return [...new Set(options)].map((role) => ({
      label: formatRoleLabel(role),
      value: role,
      active: role !== 'owner',
      inactiveReason: role === 'owner' ? 'Owner role cannot be assigned here' : undefined,
    }))
  }, [assignableRoles, selected?.role])

  const columns: Column<WorkspaceMember>[] = [
    { key: 'name', label: 'Name', sortable: true },
    { key: 'email', label: 'Email', sortable: true },
    {
      key: 'role',
      label: (
        <FilterHeader
          title="Role"
          options={roleFilterOptions}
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

  const setSelectedPatch = (patch: Partial<WorkspaceMember>) => {
    setSelected((current) => (current ? { ...current, ...patch } : current))
  }

  const handleChangeRole = async () => {
    if (!selected) return
    if (selected.role === 'owner') {
      push('Owner role cannot be changed from this panel', 'error')
      return
    }
    const nextRole = selectedRole.trim().toLowerCase()
    if (!nextRole) {
      push('Select a role first', 'warning')
      return
    }
    if (nextRole === 'owner') {
      push('Owner role cannot be assigned from this panel', 'error')
      return
    }
    if (nextRole === selected.role) {
      push('Selected role is already applied', 'info')
      return
    }
    try {
      setActionLoading('role')
      await workspaceApi.updateMemberRole(workspace.workspaceId, selected.id, nextRole)
      setSelectedPatch({ role: nextRole })
      push(`Role changed to ${nextRole}`, 'success')
      setRefreshTick((tick) => tick + 1)
    } catch (err: unknown) {
      const msg = err instanceof Error ? err.message : 'Failed to change role'
      push(msg, 'error')
    } finally {
      setActionLoading(null)
    }
  }

  const handleToggleStatus = async () => {
    if (!selected) return
    const nextStatus = selected.status === 'active' ? 'invited' : 'active'
    try {
      setActionLoading('status')
      await workspaceApi.updateMemberStatus(workspace.workspaceId, selected.id, nextStatus)
      setSelectedPatch({ status: nextStatus })
      push(nextStatus === 'active' ? 'Member activated' : 'Member deactivated', 'success')
      setRefreshTick((tick) => tick + 1)
      setConfirmAction(null)
    } catch (err: unknown) {
      const msg = err instanceof Error ? err.message : 'Failed to update member status'
      push(msg, 'error')
    } finally {
      setActionLoading(null)
    }
  }

  const handleRemoveMember = async () => {
    if (!selected) return
    try {
      setActionLoading('remove')
      await workspaceApi.removeMember(workspace.workspaceId, selected.id)
      push('Member removed', 'success')
      setSelected(null)
      setConfirmAction(null)
      setRefreshTick((tick) => tick + 1)
    } catch (err: unknown) {
      const msg = err instanceof Error ? err.message : 'Failed to remove member'
      push(msg, 'error')
    } finally {
      setActionLoading(null)
    }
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
        className="members-sidepanel-drawer"
        actionsClassName={canManageMembers ? 'member-actions-footer' : ''}
        actions={
          selected && canManageMembers ? (
            <div className="member-action-panel">
              <section className="member-action-section">
                <div className="member-action-title">Member Access</div>
                <div className="member-action-role-row">
                  <div className="member-action-role-picker">
                    <Dropdown
                      value={selectedRole}
                      options={roleOptions}
                      size="sm"
                      placeholder="Select role"
                      closeOnSelect
                      disabled={actionLoading !== null || selected.role === 'owner'}
                      onChange={(value) => setSelectedRole(value)}
                    />
                  </div>
                  <Button
                    variant="ghost"
                    className="small"
                    onClick={() => {
                      void handleChangeRole()
                    }}
                    disabled={
                      actionLoading !== null || selected.role === 'owner' || selectedRole.trim().toLowerCase() === selected.role
                    }
                  >
                    {actionLoading === 'role' ? 'Applying...' : 'Apply'}
                  </Button>
                </div>
                <Button
                  variant="ghost"
                  className="full-width"
                  onClick={() => setConfirmAction('status')}
                  disabled={actionLoading !== null || selected.role === 'owner'}
                >
                  {selected.status === 'active' ? 'Deactivate member' : 'Activate member'}
                </Button>
              </section>
              <section className="member-action-section danger">
                <div className="member-action-title">Danger Zone</div>
                <p className="helper">This permanently removes this member from the workspace.</p>
                <Button
                  variant="danger"
                  className="full-width"
                  onClick={() => setConfirmAction('remove')}
                  disabled={actionLoading !== null || selected.role === 'owner'}
                >
                  {actionLoading === 'remove' ? 'Removing...' : 'Remove from workspace'}
                </Button>
              </section>
            </div>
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
      <ConfirmDialog
        open={confirmAction === 'status' && !!selected}
        title={selected?.status === 'active' ? 'Deactivate member?' : 'Activate member?'}
        description={
          selected
            ? selected.status === 'active'
              ? `This will deactivate "${selected.name}" for now.`
              : `This will reactivate "${selected.name}".`
            : undefined
        }
        primaryLabel={
          actionLoading === 'status'
            ? selected?.status === 'active'
              ? 'Deactivating...'
              : 'Activating...'
            : selected?.status === 'active'
              ? 'Deactivate'
              : 'Activate'
        }
        primaryVariant={selected?.status === 'active' ? 'danger' : 'primary'}
        cancelLabel="Cancel"
        primaryDisabled={actionLoading !== null}
        onClose={() => setConfirmAction(null)}
        onPrimary={() => {
          void handleToggleStatus()
        }}
      />
      <ConfirmDialog
        open={confirmAction === 'remove' && !!selected}
        title="Remove member?"
        description={selected ? `This action is permanent. "${selected.name}" will be removed from this workspace.` : undefined}
        primaryLabel={actionLoading === 'remove' ? 'Removing...' : 'Remove'}
        primaryVariant="danger"
        cancelLabel="Cancel"
        primaryDisabled={actionLoading !== null}
        onClose={() => setConfirmAction(null)}
        onPrimary={() => {
          void handleRemoveMember()
        }}
      />
    </div>
  )
}

export default UsersPage
