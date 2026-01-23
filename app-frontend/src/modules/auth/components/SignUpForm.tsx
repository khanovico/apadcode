import { ChangeEvent, FormEvent, useState } from 'react'
import { useNavigate } from 'react-router-dom'
import { APP_ROUTE_PATHS } from '@consts/routePaths'
import { authState } from '@state/auth'
import { workspaceState } from '@state/workspace'
import FormField from '@ui/components/FormField'
import { authApi } from '../api'

const SignUpForm = () => {
  const [form, setForm] = useState({
    name: '',
    email: '',
    password: '',
  })
  const [status, setStatus] = useState<{ loading: boolean; error: string; success: string }>({
    loading: false,
    error: '',
    success: '',
  })
  const navigate = useNavigate()

  const update =
    (field: keyof typeof form) =>
    (e: ChangeEvent<HTMLInputElement>): void =>
      setForm((prev) => ({ ...prev, [field]: e.target.value }))

  const handleSubmit = (e: FormEvent<HTMLFormElement>) => {
    e.preventDefault()
    setStatus({ loading: true, error: '', success: '' })
    authApi
      .signup(form)
      .then((res) => {
        if (res?.token) {
          authState.setToken(res.token)
          workspaceState.clear()
          const memberships = res.memberships || []
          setStatus({ loading: false, error: '', success: 'Account ready. Redirecting…' })
          navigate(APP_ROUTE_PATHS.workspaces, {
            replace: true,
            state: memberships.length ? { memberships } : undefined,
          })
          return
        }
        setStatus({ loading: false, error: 'No session returned from server', success: '' })
      })
      .catch((err: unknown) => {
        const message = err instanceof Error ? err.message : 'Failed to create account'
        setStatus({ loading: false, error: message, success: '' })
      })
  }

  return (
    <form className="form-stack" onSubmit={handleSubmit}>
      <FormField
        label="Full name"
        name="name"
        value={form.name}
        onChange={update('name')}
        placeholder="Your name"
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
        <div className="helper">Create your account; you can start or join a workspace next.</div>
        <button className="button primary" type="submit">
          {status.loading ? 'Creating...' : 'Create account'}
        </button>
      </div>
      {status.error ? <div className="helper" style={{ color: '#ef4444' }}>{status.error}</div> : null}
      {status.success ? <div className="helper" style={{ color: '#22c55e' }}>{status.success}</div> : null}
    </form>
  )
}

export default SignUpForm
