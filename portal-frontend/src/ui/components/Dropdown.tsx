import { useEffect, useRef, useState } from 'react'

type Option = { label: string; value: string }

type Props = {
  value: string
  options: Option[]
  onChange: (value: string) => void
  placeholder?: string
  className?: string
  disabled?: boolean
  closeOnSelect?: boolean
}

const Dropdown = ({
  value,
  options,
  onChange,
  placeholder = 'Select…',
  className = '',
  disabled = false,
  closeOnSelect = false,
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
        className="dropdown-trigger"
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
          {options.map((opt) => (
            <button
              key={opt.value}
              type="button"
              className={`dropdown-item ${opt.value === value ? 'active' : ''}`}
              onClick={(event) => {
                event.preventDefault()
                event.stopPropagation()
                onChange(opt.value)
                if (closeOnSelect) setOpen(false)
              }}
            >
              {opt.label}
            </button>
          ))}
        </div>
      ) : null}
    </div>
  )
}

export default Dropdown
