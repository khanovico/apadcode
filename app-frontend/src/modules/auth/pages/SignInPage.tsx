import SignInForm from '../components/SignInForm'
import AuthLayout from '../layouts/AuthLayout'

const SignInPage = () => {
  return (
    <AuthLayout
      title="Workspace access, kept tight."
      subtitle="Sign in with your workspace ID or slug and your credentials. Invites prompt a password set."
    >
      <SignInForm />
    </AuthLayout>
  )
}

export default SignInPage
