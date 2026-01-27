import { useEffect } from 'react'
import { createPortal } from 'react-dom'
import Button from './Button'

type Props = {
  open: boolean
  title: string
  description?: string
  primaryLabel: string
  secondaryLabel?: string
  cancelLabel?: string
  primaryVariant?: 'primary' | 'ghost' | 'danger' | 'success'
  secondaryVariant?: 'primary' | 'ghost' | 'danger' | 'success'
  onPrimary: () => void
  onSecondary?: () => void
  onClose: () => void
  primaryDisabled?: boolean
  secondaryDisabled?: boolean
}

const ConfirmDialog = ({
  open,
  title,
  description,
  primaryLabel,
  secondaryLabel,
  cancelLabel = 'Cancel',
  primaryVariant = 'primary',
  secondaryVariant = 'ghost',
  onPrimary,
  onSecondary,
  onClose,
  primaryDisabled,
  secondaryDisabled,
}: Props) => {
  useEffect(() => {
    if (!open) return
    const handleEsc = (e: KeyboardEvent) => {
      if (e.key === 'Escape') onClose()
    }
    document.addEventListener('keydown', handleEsc)
    return () => document.removeEventListener('keydown', handleEsc)
  }, [open, onClose])

  if (!open) return null

  return createPortal(
    <div className="dialog-backdrop" onMouseDown={onClose}>
      <div
        className="dialog-card"
        role="dialog"
        aria-modal="true"
        aria-label={title}
        onMouseDown={(e) => e.stopPropagation()}
      >
        <div className="dialog-content">
          <h3>{title}</h3>
          {description ? <p className="helper">{description}</p> : null}
        </div>
        <div className="dialog-actions">
          {secondaryLabel && onSecondary ? (
            <Button variant={secondaryVariant} onClick={onSecondary} disabled={secondaryDisabled} type="button">
              {secondaryLabel}
            </Button>
          ) : null}
          <Button variant={primaryVariant} onClick={onPrimary} disabled={primaryDisabled} type="button">
            {primaryLabel}
          </Button>
          {cancelLabel ? (
            <Button variant="ghost" onClick={onClose} type="button">
              {cancelLabel}
            </Button>
          ) : null}
        </div>
      </div>
    </div>,
    document.body,
  )
}

export default ConfirmDialog
