import { useState } from 'react'
import Input from '@ui/components/Input'

type Props = {
  emails: string[]
  onAdd: (email: string) => void
  onRemove: (email: string) => void
  onValidationError?: (message: string) => void
}

const isValidEmail = (email: string): boolean => {
  const emailRegex = /^[^\s@]+@[^\s@]+\.[^\s@]+$/
  return emailRegex.test(email.trim())
}

const EmailTagInput = ({ emails, onAdd, onRemove, onValidationError }: Props) => {
  const [inputValue, setInputValue] = useState('')

  const handleAdd = () => {
    const email = inputValue.trim()
    if (!email) return

    if (!isValidEmail(email)) {
      onValidationError?.('Please enter a valid email address')
      return
    }

    if (emails.includes(email)) {
      onValidationError?.('This email has already been added')
      return
    }

    onAdd(email)
    setInputValue('')
  }

  return (
    <div className="tag-input">
      <Input
        type="email"
        className="small"
        value={inputValue}
        onChange={(e) => setInputValue(e.target.value)}
        onKeyDown={(e) => {
          if (e.key === 'Enter') {
            e.preventDefault()
            handleAdd()
          }
        }}
        placeholder="candidate@example.com"
        action={{
          label: '+',
          onClick: handleAdd,
          disabled: !inputValue.trim(),
          ariaLabel: 'Add email',
        }}
      />
      <div className="tag-inline-list" aria-live="polite">
        {emails.map((email) => (
          <span key={email} className="chip">
            {email}
            <button className="tag-remove" type="button" onClick={() => onRemove(email)}>
              ×
            </button>
          </span>
        ))}
      </div>
    </div>
  )
}

export default EmailTagInput

