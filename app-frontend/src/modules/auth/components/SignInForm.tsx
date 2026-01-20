import { ChangeEvent, FormEvent, useState } from 'react'
import FormField from '../../../ui/components/FormField'

const SignInForm = () => {
  const [form, setForm] = useState({
    email: '',
    password: '',
    workspaceId: '',
  })

  const update =
    (field: keyof typeof form) =>
    (e: ChangeEvent<HTMLInputElement>): void =>
      setForm((prev) => ({ ...prev, [field]: e.target.value }))

  const handleSubmit = (e: FormEvent<HTMLFormElement>) => {
    e.preventDefault()
    // TODO: wire to API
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
          Sign in
        </button>
      </div>
    </form>
  )
}

export default SignInForm
