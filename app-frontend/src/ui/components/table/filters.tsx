import { useEffect, useRef, useState } from 'react'
import { createPortal } from 'react-dom'

export type FilterOption = string | { label: string; value: string }

export type FilterHeaderProps = {
  title: string
  options: FilterOption[]
  selected: string[]
  onToggle: (value: string) => void
}

export const FilterHeader = ({ title, options, selected, onToggle }: FilterHeaderProps) => {
  const [open, setOpen] = useState(false)
  const [coords, setCoords] = useState<{ top: number; left: number }>({ top: 0, left: 0 })
  const btnRef = useRef<HTMLButtonElement | null>(null)

  const updateCoords = () => {
    const rect = btnRef.current?.getBoundingClientRect()
    if (!rect) return
    setCoords({
      top: rect.bottom + 6 + window.scrollY,
      left: rect.left + window.scrollX,
    })
  }

  useEffect(() => {
    if (!open) return
    updateCoords()
    const handleClickOutside = (e: MouseEvent) => {
      if (btnRef.current && e.target instanceof Node && btnRef.current.contains(e.target)) return
      const menu = document.getElementById(`filter-menu-${title}`)
      if (menu && menu.contains(e.target as Node)) return
      setOpen(false)
    }
    const handleEsc = (e: KeyboardEvent) => {
      if (e.key === 'Escape') setOpen(false)
    }
    const handleScroll = () => updateCoords()
    window.addEventListener('mousedown', handleClickOutside)
    window.addEventListener('scroll', handleScroll, true)
    window.addEventListener('resize', updateCoords)
    window.addEventListener('keydown', handleEsc)
    return () => {
      window.removeEventListener('mousedown', handleClickOutside)
      window.removeEventListener('scroll', handleScroll, true)
      window.removeEventListener('resize', updateCoords)
      window.removeEventListener('keydown', handleEsc)
    }
  }, [open, title])

  const normalized = options.map((opt) => (typeof opt === 'string' ? { label: opt, value: opt } : opt))

  return (
    <>
      <button
        ref={btnRef}
        className="filter-trigger"
        type="button"
        onClick={() => setOpen((o) => !o)}
      >
        {title}
        <span className={`chevron ${open ? 'open' : ''}`}>▾</span>
      </button>
      {open
        ? createPortal(
            <div
              id={`filter-menu-${title}`}
              className="filter-menu floating"
              style={{ top: coords.top, left: coords.left }}
            >
              <h5>{title}</h5>
              {normalized.map((opt) => (
                <label key={opt.value} className="filter-option">
                  <input
                    type="checkbox"
                    checked={selected.includes(opt.value)}
                    onChange={() => onToggle(opt.value)}
                  />
                  <span>{opt.label}</span>
                </label>
              ))}
            </div>,
            document.body,
          )
        : null}
    </>
  )
}

export const toggleFilter = (value: string, current: string[], setter: (v: string[]) => void) => {
  setter(current.includes(value) ? current.filter((r) => r !== value) : [...current, value])
}
