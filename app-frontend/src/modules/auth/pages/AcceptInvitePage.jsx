import AcceptInviteForm from '../components/AcceptInviteForm'
import AuthLayout from '../layouts/AuthLayout'

const AcceptInvitePage = () => {
  return (
    <AuthLayout
      title="Join your team, securely."
      subtitle="Paste the invite token from your email, set a password, and we’ll sign you in."
    >
      <AcceptInviteForm />
    </AuthLayout>
  )
}

export default AcceptInvitePage
