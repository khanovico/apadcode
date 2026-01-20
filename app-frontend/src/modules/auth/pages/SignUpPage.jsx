import SignUpForm from '../components/SignUpForm'
import AuthLayout from '../layouts/AuthLayout'

const SignUpPage = () => {
  return (
    <AuthLayout
      title="Create your workspace in minutes."
      subtitle="Set up your workspace and become its owner. Invite teammates once you are in."
    >
      <SignUpForm />
    </AuthLayout>
  )
}

export default SignUpPage
