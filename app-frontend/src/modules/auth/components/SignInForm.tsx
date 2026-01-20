import { ChangeEvent, FormEvent, useState } from 'react'
import { authState } from '../../../state/auth'
import { authApi } from '../api'
import FormField from '../../../ui/components/FormField'

const SignInForm = () => {
  const [form, setForm] = useState({
    email: '',
    password: '',
    workspaceId: '',
  })
  const [status, setStatus] = useState<{ loading: boolean; error: string; success: string }>({
    loading: false,
    error: '',
    success: '',
  })

  const update =
    (field: keyof typeof form) =>
    (e: ChangeEvent<HTMLInputElement>): void =>
      setForm((prev) => ({ ...prev, [field]: e.target.value }))

  const handleSubmit = (e: FormEvent<HTMLFormElement>) => {
    e.preventDefault()
    setStatus({ loading: true, error: '', success: '' })
    authApi
      .signin(form)
      .then((res) => {
        if (res?.token) {
          authState.setToken(res.token)
        }
        setStatus({ loading: false, error: '', success: 'Signed in.' })
      })
      .catch((err: unknown) => {
        const message = err instanceof Error ? err.message : 'Failed to sign in'
        setStatus({ loading: false, error: message, success: '' })
      })
  }

  return (
    <form className="form-stack" onSubmit={handleSubmit}>
      <FormField
        label="Workspaces"
        name="workspaceId"
        value={form.workspaceId}
        onChange={update('workspaceId')}
        placeholder="e.g. workspace-id"
        helper="Enter the workspace slug or ID you want to access."
      />
      <FormField
        label="Email"
        name="email"
        type="email"
        value={form.email}
        onChange={update('email')}
        placeholder="you@company.com"
      />
      <FormField
        label="Password"
        name="password"
        type="password"
        value={form.password}
        onChange={update('password')}
        placeholder="••••••••"
      />
      <div className="actions">
        <div className="helper">Single-use invites will prompt you to set a new password.</div>
        <button className="button primary" type="submit">
          {status.loading ? 'Signing in...' : 'Sign in'}
        </button>
      </div>
      {status.error ? <div className="helper" style={{ color: '#ef4444' }}>{status.error}</div> : null}
      {status.success ? <div className="helper" style={{ color: '#22c55e' }}>{status.success}</div> : null}
    </form>
  )
}

export default SignInForm
