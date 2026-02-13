import SignUpForm from '../components/SignUpForm'
import AuthLayout from '../layouts/AuthLayout'

const SignUpPage = () => {
  return (
    <AuthLayout
      title="Create your account in minutes."
      subtitle=""
    >
      <SignUpForm />
    </AuthLayout>
  )
}

export default SignUpPage
