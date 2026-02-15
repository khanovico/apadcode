type Props = {
  message?: string
  count?: number
  variant?: 'cards' | 'inline'
  className?: string
}

const LoadingState = ({ message = 'Loading...', count = 3, variant = 'cards', className }: Props) => {
  const rootClass = ['loading-state', variant === 'inline' ? 'loading-state-inline' : '', className || '']
    .filter(Boolean)
    .join(' ')

  return (
    <div className={rootClass} role="status" aria-live="polite" aria-label={message}>
      <div className="loading-state-header">
        <span className="loading-state-spinner" aria-hidden="true" />
        <span>{message}</span>
      </div>
      {variant === 'cards' ? (
        <div className="loading-state-grid" aria-hidden="true">
          {Array.from({ length: Math.max(1, count) }).map((_, index) => (
            <div key={index} className="loading-state-card">
              <span className="loading-state-line loading-state-line-role" />
              <span className="loading-state-line loading-state-line-title" />
              <span className="loading-state-line loading-state-line-meta" />
              <span className="loading-state-line loading-state-line-action" />
            </div>
          ))}
        </div>
      ) : null}
    </div>
  )
}

export default LoadingState
