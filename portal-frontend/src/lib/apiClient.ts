import { authState } from '@state/auth'
import { workspaceState } from '@state/workspace'
import { AUTH_ROUTES } from '@consts/routePaths'
import { API_BASE_URL, API_PREFIX } from '@/config/api'

type JSONValue = string | number | boolean | null | JSONValue[] | { [key: string]: JSONValue }

const defaultHeaders: Record<string, string> = {
  'Content-Type': 'application/json',
}

const handleUnauthorized = () => {
  authState.clear()
  workspaceState.clear()
  if (typeof window !== 'undefined') {
    window.location.replace(AUTH_ROUTES.signIn)
  }
}

const handleResponse = async <T>(resp: Response): Promise<T> => {
  const contentType = resp.headers.get('Content-Type') || ''
  const isJSON = contentType.includes('application/json')
  const body = isJSON ? await resp.json() : await resp.text()
  if (!resp.ok) {
    if (resp.status === 401) {
      const hasSession = Boolean(authState.getToken())
      if (hasSession) {
        handleUnauthorized()
        return new Promise<T>(() => {})
      }
      const message = (body && (body as any).message) || resp.statusText || 'Unauthorized'
      const error = new Error(message) as Error & { status?: number; body?: unknown }
      error.status = resp.status
      error.body = body
      throw error
    }
    const message = (body && (body as any).message) || resp.statusText || 'Request failed'
    const error = new Error(message) as Error & { status?: number; body?: unknown }
    error.status = resp.status
    error.body = body
    throw error
  }
  return body as T
}

const handleBlobResponse = async (resp: Response): Promise<Blob> => {
  if (!resp.ok) {
    if (resp.status === 401) {
      const hasSession = Boolean(authState.getToken())
      if (hasSession) {
        handleUnauthorized()
        return new Promise<Blob>(() => {})
      }
      const error = new Error(resp.statusText || 'Unauthorized') as Error & { status?: number }
      error.status = resp.status
      throw error
    }
    const contentType = resp.headers.get('Content-Type') || ''
    const isJSON = contentType.includes('application/json')
    const body = isJSON ? await resp.json() : await resp.text()
    const message = (body && (body as any).message) || resp.statusText || 'Request failed'
    const error = new Error(message) as Error & { status?: number; body?: unknown }
    error.status = resp.status
    error.body = body
    throw error
  }
  return resp.blob()
}

const buildHeaders = (): Record<string, string> => {
  const headers = { ...defaultHeaders }
  const token = authState.getToken()
  if (token) {
    headers.Authorization = `Bearer ${token}`
  }
  return headers
}

export const apiClient = {
  async get<T = unknown>(path: string): Promise<T> {
    if (!API_BASE_URL) {
      throw new Error('Backend URL is not configured (set VITE_PORTAL_BACKEND_URL)')
    }
    const resp = await fetch(`${API_BASE_URL}${API_PREFIX}${path}`, {
      method: 'GET',
      headers: buildHeaders(),
    })
    return handleResponse<T>(resp)
  },
  async getBlob(path: string): Promise<Blob> {
    if (!API_BASE_URL) {
      throw new Error('Backend URL is not configured (set VITE_PORTAL_BACKEND_URL)')
    }
    const resp = await fetch(`${API_BASE_URL}${API_PREFIX}${path}`, {
      method: 'GET',
      headers: buildHeaders(),
    })
    return handleBlobResponse(resp)
  },
  async post<T = unknown>(path: string, payload: Record<string, JSONValue> | FormData, options?: { headers?: Record<string, string> }): Promise<T> {
    if (!API_BASE_URL) {
      throw new Error('Backend URL is not configured (set VITE_PORTAL_BACKEND_URL)')
    }
    const headers = { ...buildHeaders() }
    let body: string | FormData
    const isFormData = payload instanceof FormData
    if (isFormData) {
      // For FormData, don't set Content-Type header - browser will set it with boundary
      delete headers['Content-Type']
      body = payload
    } else {
      body = JSON.stringify(payload)
    }
    // Merge any additional headers from options
    if (options?.headers) {
      Object.assign(headers, options.headers)
      // If FormData, ensure Content-Type is not set (browser needs to set it with boundary)
      if (isFormData) {
        delete headers['Content-Type']
      }
    }
    const resp = await fetch(`${API_BASE_URL}${API_PREFIX}${path}`, {
      method: 'POST',
      headers,
      body,
    })
    return handleResponse<T>(resp)
  },
  async put<T = unknown>(path: string, payload: Record<string, JSONValue>): Promise<T> {
    if (!API_BASE_URL) {
      throw new Error('Backend URL is not configured (set VITE_PORTAL_BACKEND_URL)')
    }
    const resp = await fetch(`${API_BASE_URL}${API_PREFIX}${path}`, {
      method: 'PUT',
      headers: buildHeaders(),
      body: JSON.stringify(payload),
    })
    return handleResponse<T>(resp)
  },
  async delete<T = unknown>(path: string): Promise<T> {
    if (!API_BASE_URL) {
      throw new Error('Backend URL is not configured (set VITE_PORTAL_BACKEND_URL)')
    }
    const resp = await fetch(`${API_BASE_URL}${API_PREFIX}${path}`, {
      method: 'DELETE',
      headers: buildHeaders(),
    })
    return handleResponse<T>(resp)
  },
}
