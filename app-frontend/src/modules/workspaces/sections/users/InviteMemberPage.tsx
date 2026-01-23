import { useState } from 'react'
import { Link, useNavigate, useOutletContext } from 'react-router-dom'
import { WORKSPACE_ROUTES } from '@consts/routePaths'
import { WorkspaceMembership, workspaceApi } from '@modules/workspaces/api'
import { useToast } from '@ui/components/ToastContext'
import Button from '@ui/components/Button'

type OutletCtx = { workspace: WorkspaceMembership }

const InviteMemberPage = () => {
  const { workspace } = useOutletContext<OutletCtx>()
  const navigate = useNavigate()
  const { push } = useToast()
  const [email, setEmail] = useState('')
  const [role, setRole] = useState('member')
  const [expiresInHours, setExpiresInHours] = useState(72)
  const [loading, setLoading] = useState(false)
  const [emailError, setEmailError] = useState('')

  const submit = async () => {
    if (!email) {
      setEmailError('Email is required')
      return
    }
    setEmailError('')
    setLoading(true)
    try {
      await workspaceApi.inviteMember(workspace.workspaceId, {
        email,
        role,
        expiresInHours,
      })
      navigate(WORKSPACE_ROUTES.users(workspace.workspaceSlug))
      push('Invitation sent', 'success')
    } catch (err) {
      const msg = err instanceof Error ? err.message : 'Failed to send invite'
      push(msg, 'error')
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
          {emailError ? <span className="helper" style={{ color: '#ef4444' }}>{emailError}</span> : null}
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
