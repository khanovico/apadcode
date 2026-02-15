type Props = {
  message?: string
  count?: number
}

const LoadingState = ({ message = 'Loading...', count = 3 }: Props) => {
  return (
    <div className="loading-state" role="status" aria-live="polite" aria-label={message}>
      <div className="loading-state-header">
        <span className="loading-state-spinner" aria-hidden="true" />
        <span>{message}</span>
      </div>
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
    </div>
  )
}

export default LoadingState
