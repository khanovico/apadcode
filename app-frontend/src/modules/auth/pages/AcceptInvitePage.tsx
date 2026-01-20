import AcceptInviteForm from '../components/AcceptInviteForm'
import AuthLayout from '../layouts/AuthLayout'

const AcceptInvitePage = () => {
  return (
    <AuthLayout title="Join your team" subtitle="Paste your invite token, set a password, and continue.">
      <AcceptInviteForm />
    </AuthLayout>
  )
}

export default AcceptInvitePage
