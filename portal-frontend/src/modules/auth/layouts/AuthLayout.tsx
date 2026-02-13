import { ReactNode } from 'react'
import { Link, useLocation } from 'react-router-dom'
import { AUTH_ROUTES } from '@consts/routePaths'
import ThemeToggle from '@ui/components/ThemeToggle'

const navLinks = [
  { to: AUTH_ROUTES.signIn, label: 'Sign in' },
  { to: AUTH_ROUTES.signUp, label: 'Sign up' },
  // Accept invite intentionally hidden from primary nav; accessed via invite link.
]

type Props = {
  title: string
  subtitle: string
  children: ReactNode
}

const AuthLayout = ({ title, subtitle, children }: Props) => {
  const { pathname } = useLocation()

  return (
    <div className="app-shell single-card">
      <div className="theme-toggle-floating">
        <ThemeToggle />
      </div>
      <div className="auth-card">
        <div className="card-header">
          <div>
            <div className="pill">APADCode Portal</div>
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

export default AuthLayout
