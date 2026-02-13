import { ChangeEvent } from 'react'
import Input from './Input'

type Props = {
  label: string
  name: string
  type?: string
  value: string | number
  onChange: (e: ChangeEvent<HTMLInputElement>) => void
  placeholder?: string
  helper?: string
  helperVariant?: 'default' | 'error' | 'success'
}

const FormField = ({
  label,
  name,
  type = 'text',
  value,
  onChange,
  placeholder,
  helper,
  helperVariant = 'default',
}: Props) => {
  const helperClassName =
    helperVariant === 'error'
      ? 'helper helper-error'
      : helperVariant === 'success'
        ? 'helper helper-success'
        : 'helper'

  return (
    <div className="field">
      <label htmlFor={name}>{label}</label>
      <Input
        id={name}
        name={name}
        type={type}
        value={value}
        onChange={onChange}
        placeholder={placeholder}
        autoComplete={name}
      />
      {helper ? <div className={helperClassName}>{helper}</div> : null}
    </div>
  )
}

export default FormField
