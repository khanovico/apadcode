import { InputHTMLAttributes, ReactNode } from 'react'

type InputAction = {
  label: string | ReactNode
  onClick: () => void
  disabled?: boolean
  ariaLabel?: string
}

type Props = InputHTMLAttributes<HTMLInputElement> & {
  action?: InputAction
}

const Input = ({ action, className, ...rest }: Props) => {
  const inputClassName = ['input', action ? 'input-actionable' : '', className].filter(Boolean).join(' ')

  if (!action) {
    return <input className={inputClassName} {...rest} />
  }

  return (
    <div className="input-shell">
      <input className={inputClassName} {...rest} />
      <button
        type="button"
        className="input-action"
        onClick={action.onClick}
        disabled={action.disabled}
        aria-label={action.ariaLabel || (typeof action.label === 'string' ? action.label : 'Action')}
      >
        {action.label}
      </button>
    </div>
  )
}

export default Input
