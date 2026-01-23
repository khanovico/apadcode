import { InputHTMLAttributes } from 'react'

type Props = Omit<InputHTMLAttributes<HTMLInputElement>, 'type'> & {
  label?: string
}

const Checkbox = ({ label, className, ...rest }: Props) => {
  const classes = ['checkbox', className].filter(Boolean).join(' ')
  return (
    <label className={classes}>
      <input type="checkbox" {...rest} />
      {label ? <span className="checkbox-label">{label}</span> : null}
    </label>
  )
}

export default Checkbox
