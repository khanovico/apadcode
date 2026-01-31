import { ChangeEvent, FormEvent, useEffect, useState } from 'react'
import { useNavigate, useSearchParams } from 'react-router-dom'
import { authApi } from '../api'
import { authState } from '../../../state/auth'
import { workspaceState } from '../../../state/workspace'
import FormField from '../../../ui/components/FormField'

type InviteForm = {
  token: string
  name: string
  password: string
}

const AcceptInviteForm = () => {
  const [form, setForm] = useState<InviteForm>({ token: '', name: '', password: '' })
  const [status, setStatus] = useState<{ loading: boolean; error: string; success: string }>({
    loading: false,
    error: '',
    success: '',
  })
  const navigate = useNavigate()
  const [searchParams] = useSearchParams()

  useEffect(() => {
    const tokenParam = searchParams.get('token')
    if (!tokenParam) return
    setForm((prev) => (prev.token ? prev : { ...prev, token: tokenParam }))
  }, [searchParams])

  const update =
    (field: keyof InviteForm) =>
    (e: ChangeEvent<HTMLInputElement>): void =>
      setForm((prev) => ({ ...prev, [field]: e.target.value }))

  const handleSubmit = (e: FormEvent<HTMLFormElement>) => {
    e.preventDefault()
    setStatus({ loading: true, error: '', success: '' })
    authApi
      .acceptInvite(form)
      .then((res) => {
        if (res?.token) {
          authState.setToken(res.token)
          if (res.workspace) {
            workspaceState.set({
              id: res.workspace.id,
              slug: res.workspace.slug,
              name: res.workspace.name,
              role: res.role,
            })
            setStatus({ loading: false, error: '', success: 'Invite accepted. Redirecting…' })
            navigate(`/${res.workspace.slug}`)
            return
          }
        }
        setStatus({ loading: false, error: 'Invite accepted, but workspace is missing.', success: '' })
      })
      .catch((err: unknown) => {
        const message = err instanceof Error ? err.message : 'Failed to accept invite'
        setStatus({ loading: false, error: message, success: '' })
      })
  }

  return (
    <form className="form-stack" onSubmit={handleSubmit}>
      <FormField
        label="Invite token"
        name="token"
        value={form.token}
        onChange={update('token')}
        placeholder="Paste token from your email link"
      />
      <FormField label="Full name" name="name" value={form.name} onChange={update('name')} placeholder="Your name" />
      <FormField
        label="Set password"
        name="password"
        type="password"
        value={form.password}
        onChange={update('password')}
        placeholder="••••••••"
        helper="Minimum 8 characters"
      />
      <div className="actions">
        <div className="helper">Use the emailed link to land on this page.</div>
        <button className="button primary" type="submit">
          {status.loading ? 'Accepting...' : 'Accept invite'}
        </button>
      </div>
      {status.error ? <div className="helper" style={{ color: '#ef4444' }}>{status.error}</div> : null}
      {status.success ? <div className="helper" style={{ color: '#22c55e' }}>{status.success}</div> : null}
    </form>
  )
}

export default AcceptInviteForm
