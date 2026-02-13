import { ChangeEvent, ClipboardEvent, FormEvent, KeyboardEvent, useRef, useState } from 'react'
import { useNavigate } from 'react-router-dom'
import { APP_ROUTE_PATHS } from '@consts/routePaths'
import { authState } from '@state/auth'
import { workspaceState } from '@state/workspace'
import FormField from '@ui/components/FormField'
import { useToast } from '@ui/components/ToastContext'
import { authApi } from '../api'

const DEFAULT_VERIFICATION_CODE_LENGTH = 6
const MIN_PASSWORD_LENGTH = 8

type SignUpFormState = {
  name: string
  email: string
  password: string
  passwordConfirmation: string
}

type SignUpStatus = {
  loading: boolean
  sendingCode: boolean
  error: string
  success: string
}

type VerificationState = {
  requested: boolean
  codeLength: number
  expiresInSeconds: number
}

const normalizeCodeInput = (value: string): string => value.toUpperCase().replace(/[^A-Z0-9]/g, '')

const formatExpiration = (expiresInSeconds: number): string => {
  if (expiresInSeconds <= 0) {
    return 'the configured expiry window'
  }

  if (expiresInSeconds % 3600 === 0) {
    const hours = expiresInSeconds / 3600
    return `${hours} hour${hours > 1 ? 's' : ''}`
  }

  const minutes = Math.ceil(expiresInSeconds / 60)
  return `${minutes} minute${minutes > 1 ? 's' : ''}`
}

const validateBasicSignupInput = (form: SignUpFormState): string => {
  if (!form.name.trim() || !form.email.trim() || !form.password || !form.passwordConfirmation) {
    return 'Name, email, password, and password confirmation are required'
  }
  if (form.password.length < MIN_PASSWORD_LENGTH) {
    return `Password must be at least ${MIN_PASSWORD_LENGTH} characters`
  }
  if (form.password !== form.passwordConfirmation) {
    return 'Password and confirmation must match'
  }
  return ''
}

const SignUpForm = () => {
  const [form, setForm] = useState<SignUpFormState>({
    name: '',
    email: '',
    password: '',
    passwordConfirmation: '',
  })
  const [verification, setVerification] = useState<VerificationState>({
    requested: false,
    codeLength: DEFAULT_VERIFICATION_CODE_LENGTH,
    expiresInSeconds: 0,
  })
  const [verificationDigits, setVerificationDigits] = useState<string[]>(
    Array.from({ length: DEFAULT_VERIFICATION_CODE_LENGTH }, () => ''),
  )
  const [status, setStatus] = useState<SignUpStatus>({
    loading: false,
    sendingCode: false,
    error: '',
    success: '',
  })
  const codeInputRefs = useRef<Array<HTMLInputElement | null>>([])
  const { push } = useToast()
  const navigate = useNavigate()
  const hasPasswordInput = form.password.length > 0 || form.passwordConfirmation.length > 0
  const passwordsMatch = form.password === form.passwordConfirmation
  const showPasswordMismatch = hasPasswordInput && !passwordsMatch

  const resetVerificationState = () => {
    setVerification({
      requested: false,
      codeLength: DEFAULT_VERIFICATION_CODE_LENGTH,
      expiresInSeconds: 0,
    })
    setVerificationDigits(Array.from({ length: DEFAULT_VERIFICATION_CODE_LENGTH }, () => ''))
  }

  const focusVerificationInput = (index: number) => {
    const target = codeInputRefs.current[index]
    if (target) {
      target.focus()
      target.select()
    }
  }

  const clearVerificationInputs = () => {
    setVerificationDigits(Array.from({ length: verification.codeLength }, () => ''))
    window.requestAnimationFrame(() => focusVerificationInput(0))
  }

  const applyVerificationCode = (rawValue: string, startIndex: number) => {
    const normalized = normalizeCodeInput(rawValue)
    if (!normalized) {
      return
    }

    setVerificationDigits((previous) => {
      const next = [...previous]
      let cursor = startIndex
      for (const char of normalized) {
        if (cursor >= next.length) {
          break
        }
        next[cursor] = char
        cursor += 1
      }
      const focusIndex = Math.min(cursor, next.length - 1)
      window.requestAnimationFrame(() => focusVerificationInput(focusIndex))
      return next
    })
  }

  const update =
    (field: keyof SignUpFormState) =>
    (event: ChangeEvent<HTMLInputElement>): void => {
      const nextValue = event.target.value
      setForm((previous) => ({ ...previous, [field]: nextValue }))
      if (field === 'email' && nextValue !== form.email) {
        resetVerificationState()
      }
    }

  const requestVerificationCode = (isResend = false) => {
    const validationError = validateBasicSignupInput(form)
    if (validationError) {
      setStatus((previous) => ({
        ...previous,
        error: validationError,
        success: '',
      }))
      return
    }

    setStatus((previous) => ({ ...previous, sendingCode: true, error: '', success: '' }))
    authApi
      .sendSignupVerificationCode({ email: form.email.trim() })
      .then((response) => {
        const codeLength =
          Number.isInteger(response.codeLength) && response.codeLength > 0
            ? response.codeLength
            : DEFAULT_VERIFICATION_CODE_LENGTH
        setVerification({
          requested: true,
          codeLength,
          expiresInSeconds: response.expiresInSeconds || 0,
        })
        setVerificationDigits(Array.from({ length: codeLength }, () => ''))
        setStatus((previous) => ({
          ...previous,
          sendingCode: false,
          error: '',
          success: `${isResend ? 'Verification code resent' : 'Verification code sent'}. It expires in ${formatExpiration(response.expiresInSeconds || 0)}.`,
        }))
        window.requestAnimationFrame(() => focusVerificationInput(0))
      })
      .catch((err: unknown) => {
        const message = err instanceof Error ? err.message : 'Failed to send verification code'
        setStatus((previous) => ({ ...previous, sendingCode: false, error: '', success: '' }))
        push(message, 'error')
      })
  }

  const handleVerificationChange = (index: number, value: string) => {
    const normalized = normalizeCodeInput(value)
    if (normalized.length > 1) {
      applyVerificationCode(normalized, index)
      return
    }

    setVerificationDigits((previous) => {
      const next = [...previous]
      next[index] = normalized
      return next
    })

    if (normalized && index < verificationDigits.length - 1) {
      window.requestAnimationFrame(() => focusVerificationInput(index + 1))
    }
  }

  const handleVerificationKeyDown = (index: number, event: KeyboardEvent<HTMLInputElement>) => {
    if (event.key === 'Backspace' && !verificationDigits[index] && index > 0) {
      window.requestAnimationFrame(() => focusVerificationInput(index - 1))
      return
    }
    if (event.key === 'ArrowLeft' && index > 0) {
      window.requestAnimationFrame(() => focusVerificationInput(index - 1))
      return
    }
    if (event.key === 'ArrowRight' && index < verificationDigits.length - 1) {
      window.requestAnimationFrame(() => focusVerificationInput(index + 1))
    }
  }

  const handleVerificationPaste = (index: number, event: ClipboardEvent<HTMLInputElement>) => {
    event.preventDefault()
    applyVerificationCode(event.clipboardData.getData('text'), index)
  }

  const handleSubmit = (event: FormEvent<HTMLFormElement>) => {
    event.preventDefault()

    const validationError = validateBasicSignupInput(form)
    if (validationError) {
      setStatus((previous) => ({
        ...previous,
        error: validationError,
        success: '',
      }))
      return
    }

    if (!verification.requested) {
      requestVerificationCode(false)
      return
    }

    const verificationCode = verificationDigits.join('')
    if (verificationCode.length !== verification.codeLength) {
      setStatus((previous) => ({
        ...previous,
        error: `Enter the full ${verification.codeLength}-character verification code`,
        success: '',
      }))
      return
    }

    setStatus((previous) => ({ ...previous, loading: true, error: '', success: '' }))
    authApi
      .signup({
        name: form.name.trim(),
        email: form.email.trim(),
        password: form.password,
        verificationCode,
      })
      .then((res) => {
        if (res?.token) {
          authState.setToken(res.token)
          workspaceState.clear()
          const memberships = res.memberships || []
          setStatus((previous) => ({
            ...previous,
            loading: false,
            error: '',
            success: 'Account ready. Redirecting…',
          }))
          navigate(APP_ROUTE_PATHS.workspaces, {
            replace: true,
            state: memberships.length ? { memberships } : undefined,
          })
          return
        }
        setStatus((previous) => ({
          ...previous,
          loading: false,
          error: 'No session returned from server',
          success: '',
        }))
      })
      .catch((err: unknown) => {
        const message = err instanceof Error ? err.message : 'Failed to create account'
        const normalizedMessage = message.toLowerCase()
        const hasVerificationCodeError =
          normalizedMessage.includes('verification code') ||
          normalizedMessage.includes('invalid or expired verification code')

        if (hasVerificationCodeError) {
          clearVerificationInputs()
          setStatus((previous) => ({ ...previous, loading: false, error: '', success: '' }))
          push('Verification code is invalid or expired. Please try again.', 'error')
          return
        }

        setStatus((previous) => ({ ...previous, loading: false, error: '', success: '' }))
        push(message, 'error')
      })
  }

  return (
    <form className="form-stack" onSubmit={handleSubmit}>
      <FormField
        label="Full name"
        name="name"
        value={form.name}
        onChange={update('name')}
        placeholder="Your name"
      />
      <FormField
        label="Email"
        name="email"
        type="email"
        value={form.email}
        onChange={update('email')}
        placeholder="you@company.com"
      />
      <FormField
        label="Password"
        name="password"
        type="password"
        value={form.password}
        onChange={update('password')}
        placeholder="••••••••"
      />
      <FormField
        label="Confirm password"
        name="passwordConfirmation"
        type="password"
        value={form.passwordConfirmation}
        onChange={update('passwordConfirmation')}
        placeholder="••••••••"
        helper={showPasswordMismatch ? 'Passwords do not match' : undefined}
        helperVariant={showPasswordMismatch ? 'error' : 'default'}
      />

      {verification.requested ? (
        <div className="verification-panel">
          <span className="helper">
            Enter the {verification.codeLength}-character code sent to your email.
          </span>
          <div className="verification-code-row">
            <div className="verification-code-inputs">
              {verificationDigits.map((digit, index) => (
                <input
                  key={`verification-${index}`}
                  ref={(node) => {
                    codeInputRefs.current[index] = node
                  }}
                  className="verification-code-input"
                  inputMode="text"
                  autoComplete="one-time-code"
                  maxLength={1}
                  value={digit}
                  onChange={(value) => handleVerificationChange(index, value.target.value)}
                  onKeyDown={(value) => handleVerificationKeyDown(index, value)}
                  onPaste={(value) => handleVerificationPaste(index, value)}
                  aria-label={`Verification code character ${index + 1}`}
                  disabled={status.loading || status.sendingCode}
                />
              ))}
            </div>
            <button
              className="button small verification-resend"
              type="button"
              onClick={() => requestVerificationCode(true)}
              disabled={status.loading || status.sendingCode}
            >
              {status.sendingCode ? 'Sending...' : 'Resend'}
            </button>
          </div>
        </div>
      ) : null}

      <div className="actions">
        <div className={`helper${verification.requested ? ' helper-success' : ''}`}>
          {verification.requested
            ? status.success || `Verification code sent. It expires in ${formatExpiration(verification.expiresInSeconds)}.`
            : 'Click Create account to send a verification code to your email.'}
        </div>
        <button
          className="button primary"
          type="submit"
          disabled={status.loading || status.sendingCode || showPasswordMismatch}
        >
          {status.loading
            ? 'Creating...'
            : status.sendingCode
              ? 'Sending code...'
              : verification.requested
                ? 'Verify & create account'
                : 'Create account'}
        </button>
      </div>

      {status.error ? <div className="helper helper-error">{status.error}</div> : null}
      {status.success && !verification.requested ? <div className="helper helper-success">{status.success}</div> : null}
    </form>
  )
}

export default SignUpForm
