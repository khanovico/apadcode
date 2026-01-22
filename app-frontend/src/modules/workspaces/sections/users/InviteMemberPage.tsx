import { useState } from 'react'
import { Link, useOutletContext, useNavigate } from 'react-router-dom'
import Button from '@ui/components/Button'
import { workspaceApi, WorkspaceMembership } from '../../api'
import { WORKSPACE_ROUTES } from '@consts/routePaths'

type OutletCtx = { workspace: WorkspaceMembership }

const InviteMemberPage = () => {
  const { workspace } = useOutletContext<OutletCtx>()
  const navigate = useNavigate()
  const [email, setEmail] = useState('')
  const [role, setRole] = useState('member')
  const [expiresInHours, setExpiresInHours] = useState(72)
  const [loading, setLoading] = useState(false)
  const [error, setError] = useState('')
  const [success, setSuccess] = useState('')

  const submit = async () => {
    if (!email) {
      setError('Email is required')
      return
    }
    setLoading(true)
    setError('')
    setSuccess('')
    try {
      await workspaceApi.inviteMember(workspace.workspaceId, {
        email,
        role,
        expiresInHours,
      })
      setSuccess('Invitation sent')
      setEmail('')
    } catch (err) {
      const msg = err instanceof Error ? err.message : 'Failed to send invite'
      setError(msg)
    } finally {
      setLoading(false)
    }
  }

  return (
    <div className="panel">
      <div className="panel-header">
        <div>
          <div className="eyebrow">Users</div>
          <h2 style={{ margin: '6px 0' }}>Invite new member</h2>
          <p className="helper">Send a workspace invitation by email.</p>
        </div>
        <div className="actions">
          <Button variant="ghost" onClick={() => navigate(-1)}>
            ← Back
          </Button>
        </div>
      </div>

      <div className="form-stack" style={{ maxWidth: 420 }}>
        <label className="field">
          <span>Email</span>
          <input
            className="input"
            type="email"
            placeholder="name@example.com"
            value={email}
            onChange={(e) => setEmail(e.target.value)}
          />
        </label>

        <label className="field">
          <span>Role</span>
          <select className="input" value={role} onChange={(e) => setRole(e.target.value)}>
            <option value="member">Member</option>
            <option value="admin">Admin</option>
          </select>
        </label>

        <label className="field">
          <span>Expires in (hours)</span>
          <input
            className="input"
            type="number"
            min={1}
            max={240}
            value={expiresInHours}
            onChange={(e) => setExpiresInHours(Number(e.target.value))}
          />
        </label>

        {error ? <div className="helper" style={{ color: '#ef4444' }}>{error}</div> : null}
        {success ? <div className="helper" style={{ color: '#16a34a' }}>{success}</div> : null}

        <div className="actions">
          <Button variant="primary" onClick={submit} disabled={loading}>
            {loading ? 'Sending...' : 'Send invite'}
          </Button>
          <Link to={WORKSPACE_ROUTES.users(workspace.workspaceSlug)} className="button ghost">
            Cancel
          </Link>
        </div>
      </div>
    </div>
  )
}

export default InviteMemberPage
