import { useState } from 'react'
import FormField from '../../../ui/components/FormField'

const AcceptInviteForm = () => {
  const [form, setForm] = useState({
    token: '',
    name: '',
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
        label="Invite token"
        name="token"
        value={form.token}
        onChange={update('token')}
        placeholder="Paste the token from your email link"
        helper="Token encodes the workspace you are joining."
      />
      <FormField
        label="Full name"
        name="name"
        value={form.name}
        onChange={update('name')}
        placeholder="Your name"
      />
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
        <div className="helper">After acceptance, you will be signed in automatically.</div>
        <button className="button primary" type="submit">
          Accept invite
        </button>
      </div>
    </form>
  )
}

export default AcceptInviteForm
