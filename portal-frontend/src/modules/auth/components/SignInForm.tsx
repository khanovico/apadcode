import { ChangeEvent, FormEvent, useState } from 'react'
import { useNavigate } from 'react-router-dom'
import { APP_ROUTE_PATHS } from '@consts/routePaths'
import { authState } from '@state/auth'
import { workspaceState } from '@state/workspace'
import FormField from '@ui/components/FormField'
import { useToast } from '@ui/components/ToastContext'
import { authApi } from '../api'

const SignInForm = () => {
  const [form, setForm] = useState({
    email: '',
    password: '',
  })
  const [status, setStatus] = useState<{ loading: boolean; error: string; success: string }>({
    loading: false,
    error: '',
    success: '',
  })
  const { push } = useToast()
  const navigate = useNavigate()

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
          workspaceState.clear()
          const memberships = res.memberships || []
          setStatus({ loading: false, error: '', success: 'Signed in. Redirecting…' })
          navigate(APP_ROUTE_PATHS.workspaces, {
            replace: true,
            state: memberships.length ? { memberships } : undefined,
          })
          return
        }
        setStatus({ loading: false, error: 'No session returned from server', success: '' })
      })
      .catch((err: unknown) => {
        const unauthorized = typeof err === 'object' && err !== null && 'status' in err && (err as { status?: number }).status === 401
        const message = unauthorized ? 'Email or password is incorrect' : err instanceof Error ? err.message : 'Failed to sign in'
        setStatus({ loading: false, error: message, success: '' })
        push(message, 'error')
      })
  }

  return (
    <form className="form-stack" onSubmit={handleSubmit}>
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
        <div className="helper">You will pick a workspace (or create one) after signing in.</div>
        <button className="button primary" type="submit">
          {status.loading ? 'Signing in...' : 'Sign in'}
        </button>
      </div>
      {status.error ? <div className="helper helper-error">{status.error}</div> : null}
      {status.success ? <div className="helper helper-success">{status.success}</div> : null}
    </form>
  )
}

export default SignInForm
