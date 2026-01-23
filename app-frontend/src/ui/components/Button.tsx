import { ButtonHTMLAttributes, PropsWithChildren } from 'react'

type ButtonProps = {
  variant?: 'primary' | 'ghost' | 'danger' | 'success'
  fullWidth?: boolean
} & ButtonHTMLAttributes<HTMLButtonElement>

const Button = ({
  children,
  variant = 'primary',
  fullWidth = false,
  className = '',
  ...rest
}: PropsWithChildren<ButtonProps>) => {
  const classes = ['button', variant, fullWidth ? 'full-width' : '', className].filter(Boolean).join(' ')
  return (
    <button className={classes} {...rest}>
      {children}
    </button>
  )
}

export default Button
