import { Link, useLocation } from 'react-router-dom'
import PropTypes from 'prop-types'
import ThemeToggle from '../../../ui/components/ThemeToggle'
const navLinks = [
  { to: '/auth/signin', label: 'Sign in' },
  { to: '/auth/signup', label: 'Sign up' },
]

const AuthLayout = ({ title, subtitle, children }) => {
  const { pathname } = useLocation()

  return (
    <div className="app-shell single-card">
      <div className="theme-toggle-floating">
        <ThemeToggle />
      </div>
      <div className="auth-card">
        <div className="card-header">
          <div>
            <div className="pill">APAD Portal</div>
            <h1 className="card-title">{title}</h1>
            <p className="card-subtitle">{subtitle}</p>
          </div>
        </div>

        <nav className="tabs" aria-label="Auth navigation">
          {navLinks.map((link) => (
            <Link key={link.to} to={link.to} className={`tab ${pathname === link.to ? 'active' : ''}`}>
              {link.label}
            </Link>
          ))}
        </nav>

        <div style={{ marginTop: '16px' }}>{children}</div>
      </div>
    </div>
  )
}

AuthLayout.propTypes = {
  title: PropTypes.string.isRequired,
  subtitle: PropTypes.string.isRequired,
  children: PropTypes.node.isRequired,
}

export default AuthLayout
