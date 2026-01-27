import { createPortal } from 'react-dom'
import { PropsWithChildren, ReactNode, useEffect } from 'react'

type ModalProps = {
  open: boolean
  onClose: () => void
  ariaLabel: string
  className?: string
  bodyClassName?: string
  header?: ReactNode
  footer?: ReactNode
}

const Modal = ({
  open,
  onClose,
  ariaLabel,
  className = '',
  bodyClassName = '',
  header,
  footer,
  children,
}: PropsWithChildren<ModalProps>) => {
  useEffect(() => {
    if (!open) return
    const handleEsc = (event: KeyboardEvent) => {
      if (event.key === 'Escape') onClose()
    }
    document.addEventListener('keydown', handleEsc)
    return () => document.removeEventListener('keydown', handleEsc)
  }, [open, onClose])

  if (!open) return null

  return createPortal(
    <div className="dialog-backdrop" onMouseDown={onClose}>
      <div
        className={`dialog-card modal-card ${className}`.trim()}
        role="dialog"
        aria-modal="true"
        aria-label={ariaLabel}
        onMouseDown={(event) => event.stopPropagation()}
      >
        {header ? <header className="modal-header">{header}</header> : null}
        <div className={`modal-body ${bodyClassName}`.trim()}>{children}</div>
        {footer ? <footer className="modal-footer">{footer}</footer> : null}
      </div>
    </div>,
    document.body,
  )
}

export default Modal
