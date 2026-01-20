import { Link, useLocation } from 'react-router-dom'
import PropTypes from 'prop-types'
import ThemeToggle from '../../../ui/components/ThemeToggle'
import { useTheme } from '../../../ui/hooks/useTheme'

const navLinks = [
  { to: '/auth/signin', label: 'Sign in' },
  { to: '/auth/signup', label: 'Sign up' },
  { to: '/auth/accept-invite', label: 'Accept invite' },
]

const AuthLayout = ({ title, subtitle, children }) => {
  const { theme, toggle } = useTheme()
  const { pathname } = useLocation()

  return (
    <div className="app-shell">
      <div className="auth-grid">
        <div className="hero">
          <div className="pill">APAD Portal</div>
          <h1>{title}</h1>
          <p>{subtitle}</p>
          <div className="subtle-card" style={{ marginTop: '14px' }}>
            <div className="eyebrow">Security first</div>
            Tokens are workspace-scoped and invites expire; roles map to capabilities.
          </div>
        </div>

        <div className="auth-card">
          <div className="card-header">
            <nav className="tabs" aria-label="Auth navigation">
              {navLinks.map((link) => (
                <Link
                  key={link.to}
                  to={link.to}
                  className={`tab ${pathname === link.to ? 'active' : ''}`}
                >
                  {link.label}
                </Link>
              ))}
            </nav>
            <ThemeToggle theme={theme} onToggle={toggle} />
          </div>
          {children}
        </div>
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
