type Props = {
  value?: number | null
  max?: number
  className?: string
  emptyLabel?: string
  title?: string
}

const StarRating = ({ value, max = 5, className = '', emptyLabel = '—', title }: Props) => {
  const safeMax = Number.isFinite(max) ? Math.max(1, Math.round(max)) : 5
  const isValid = typeof value === 'number' && Number.isFinite(value)

  if (!isValid) {
    return <span className={['helper', className].filter(Boolean).join(' ')}>{emptyLabel}</span>
  }

  const clamped = Math.max(0, Math.min(safeMax, value))
  const filled = Math.round(clamped)
  const stars = Array.from({ length: safeMax }, (_, idx) => (idx < filled ? '★' : '☆')).join('')
  const label = title ?? `${clamped.toFixed(1)}/${safeMax.toFixed(1)}`

  return (
    <span
      className={['star-rating', 'helper', className].filter(Boolean).join(' ')}
      title={label}
      aria-label={label}
      role="img"
    >
      {stars}
    </span>
  )
}

export default StarRating
