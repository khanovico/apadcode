import SignUpForm from '../components/SignUpForm'
import AuthLayout from '../layouts/AuthLayout'

const SignUpPage = () => {
  return (
    <AuthLayout
      title="Create your account in minutes."
      subtitle="Set up your login first. You can join or start a workspace after signing in."
    >
      <SignUpForm />
    </AuthLayout>
  )
}

export default SignUpPage
