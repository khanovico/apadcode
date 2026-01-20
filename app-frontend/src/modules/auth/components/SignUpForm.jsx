import { useState } from 'react'
import FormField from '../../../ui/components/FormField'

const SignUpForm = () => {
  const [form, setForm] = useState({
    name: '',
    email: '',
    workspaceName: '',
    password: '',
  })

  const update = (field) => (e) => setForm((prev) => ({ ...prev, [field]: e.target.value }))

  const handleSubmit = (e) => {
    e.preventDefault()
    // TODO: wire to API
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
          Create account
        </button>
      </div>
    </form>
  )
}

export default SignUpForm
