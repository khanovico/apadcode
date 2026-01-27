import { createContext, useContext, useState, ReactNode, useCallback, useEffect } from 'react'

export type ToastKind = 'success' | 'error' | 'warning' | 'info'

export type Toast = {
  id: number
  message: string
  kind: ToastKind
}

type ToastCtx = {
  toasts: Toast[]
  push: (message: string, kind?: ToastKind, durationMs?: number) => void
  remove: (id: number) => void
}

const ToastContext = createContext<ToastCtx | undefined>(undefined)

let idCounter = 1

export const ToastProvider = ({ children }: { children: ReactNode }) => {
  const [toasts, setToasts] = useState<Toast[]>([])

  const remove = useCallback((id: number) => {
    setToasts((prev) => prev.filter((t) => t.id !== id))
  }, [])

  const push = useCallback(
    (message: string, kind: ToastKind = 'info', durationMs = 4200) => {
      const id = idCounter++
      setToasts((prev) => [...prev, { id, message, kind }])
      if (durationMs > 0) {
        setTimeout(() => remove(id), durationMs)
      }
    },
    [remove],
  )

  return <ToastContext.Provider value={{ toasts, push, remove }}>{children}</ToastContext.Provider>
}

export const useToast = () => {
  const ctx = useContext(ToastContext)
  if (!ctx) {
    throw new Error('useToast must be used within ToastProvider')
  }
  return ctx
}

export const ToastViewport = () => {
  const { toasts, remove } = useToast()

  useEffect(() => {
    // noop to ensure component subscribes
  }, [toasts])

  return (
    <div className="toast-viewport">
      {toasts.map((toast) => (
        <div key={toast.id} className={`toast toast-${toast.kind}`}>
          <span>{toast.message}</span>
          <button onClick={() => remove(toast.id)} aria-label="Close toast">
            ×
          </button>
        </div>
      ))}
    </div>
  )
}
