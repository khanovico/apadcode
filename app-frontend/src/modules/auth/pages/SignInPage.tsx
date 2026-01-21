import SignInForm from '../components/SignInForm'
import AuthLayout from '../layouts/AuthLayout'

const SignInPage = () => {
  return (
    <AuthLayout
      title="Workspace access, kept tight."
      subtitle="Sign in to your account, then choose which workspace to enter or create."
    >
      <SignInForm />
    </AuthLayout>
  )
}

export default SignInPage
