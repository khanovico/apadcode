import { ReactNode } from 'react'
import { Link } from 'react-router-dom'

type Props = {
  icon: ReactNode
  label: string
  to?: string
  onClick?: () => void
  variant?: 'primary' | 'ghost' | 'danger' | 'success'
  className?: string
  type?: 'button' | 'submit' | 'reset'
  disabled?: boolean
}

const IconButton = ({
  icon,
  label,
  to,
  onClick,
  variant = 'ghost',
  className = '',
  type = 'button',
  disabled = false,
}: Props) => {
  const classes = ['button', variant, 'icon-only', className].filter(Boolean).join(' ')
  if (to) {
    return (
      <Link to={to} className={classes} aria-label={label} title={label} aria-disabled={disabled}>
        <span className="icon">{icon}</span>
      </Link>
    )
  }
  return (
    <button type={type} className={classes} aria-label={label} title={label} onClick={onClick} disabled={disabled}>
      <span className="icon">{icon}</span>
    </button>
  )
}

export default IconButton
