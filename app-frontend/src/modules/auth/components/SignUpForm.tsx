import { ChangeEvent, FormEvent, useState } from 'react'
import { authApi } from '../api'
import FormField from '../../../ui/components/FormField'

const SignUpForm = () => {
  const [form, setForm] = useState({
    name: '',
    email: '',
    workspaceName: '',
    password: '',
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
      .signup(form)
      .then(() => {
        setStatus({ loading: false, error: '', success: 'Account created. You can sign in now.' })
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
        label="Workspace name"
        name="workspaceName"
        value={form.workspaceName}
        onChange={update('workspaceName')}
        placeholder="Product Team"
        helper="We will create your workspace and set you as the owner."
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
        <div className="helper">You can invite teammates after you sign in.</div>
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
