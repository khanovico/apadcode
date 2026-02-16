import { useEffect, useRef, useState } from 'react'

type Option = {
  label: string
  value: string
  metaLabel?: string
  metaClassName?: string
  metaTitle?: string
  active?: boolean
  inactiveReason?: string
  inactive_reason?: string
}

type Props = {
  value: string
  options: Option[]
  onChange: (value: string) => void
  placeholder?: string
  className?: string
  disabled?: boolean
  closeOnSelect?: boolean
  size?: 'md' | 'sm'
}

const Dropdown = ({
  value,
  options,
  onChange,
  placeholder = 'Select…',
  className = '',
  disabled = false,
  closeOnSelect = true,
  size = 'md',
}: Props) => {
  const [open, setOpen] = useState(false)
  const ref = useRef<HTMLDivElement | null>(null)
  const current = options.find((o) => o.value === value)

  useEffect(() => {
    if (!open) return
    const onClick = (e: MouseEvent | PointerEvent | TouchEvent) => {
      if (ref.current && e.target instanceof Node && ref.current.contains(e.target)) return
      setOpen(false)
    }
    const onKeyDown = (e: KeyboardEvent) => {
      if (e.key === 'Escape') setOpen(false)
    }
    document.addEventListener('pointerdown', onClick, true)
    document.addEventListener('touchstart', onClick, true)
    document.addEventListener('keydown', onKeyDown)
    return () => {
      document.removeEventListener('pointerdown', onClick, true)
      document.removeEventListener('touchstart', onClick, true)
      document.removeEventListener('keydown', onKeyDown)
    }
  }, [open])

  useEffect(() => {
    if (disabled && open) setOpen(false)
  }, [disabled, open])

  return (
    <div className={`dropdown ${className}`} ref={ref}>
      <button
        type="button"
        className={`dropdown-trigger ${size === 'sm' ? 'small' : ''}`}
        disabled={disabled}
        onClick={() => {
          if (disabled) return
          setOpen((o) => !o)
        }}
      >
        <span>{current ? current.label : placeholder}</span>
        <span className={`chevron ${open ? 'open' : ''}`}>▾</span>
      </button>
      {open ? (
        <div className="dropdown-menu">
          {options.length === 0 ? (
            <div className="dropdown-empty">No options are available</div>
          ) : (
            options.map((opt) => {
              const isOptionActive = opt.active !== false
              const inactiveReason = opt.inactiveReason || opt.inactive_reason
              return (
                <button
                  key={opt.value}
                  type="button"
                  className={`dropdown-item ${opt.value === value ? 'active' : ''} ${isOptionActive ? '' : 'inactive'}`}
                  aria-disabled={!isOptionActive}
                  title={!isOptionActive && inactiveReason ? inactiveReason : undefined}
                  onClick={(event) => {
                    event.preventDefault()
                    event.stopPropagation()
                    if (!isOptionActive) return
                    onChange(opt.value)
                    if (closeOnSelect) setOpen(false)
                  }}
                >
                  <span className="dropdown-item-content">
                    <span className="dropdown-item-label">{opt.label}</span>
                    {isOptionActive ? (
                      opt.metaLabel ? (
                        <span
                          className={opt.metaClassName ? `${opt.metaClassName} dropdown-item-meta` : 'chip subtle dropdown-item-meta'}
                          title={opt.metaTitle}
                        >
                          {opt.metaLabel}
                        </span>
                      ) : null
                    ) : (
                      inactiveReason ? <span className="dropdown-item-reason">{inactiveReason}</span> : null
                    )}
                  </span>
                </button>
              )
            })
          )}
        </div>
      ) : null}
    </div>
  )
}

export default Dropdown
