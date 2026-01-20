import { API_BASE_URL, API_PREFIX } from '../config/api'
import { authState } from '../state/auth'

type JSONValue = string | number | boolean | null | JSONValue[] | { [key: string]: JSONValue }

const defaultHeaders: Record<string, string> = {
  'Content-Type': 'application/json',
}

const handleResponse = async <T>(resp: Response): Promise<T> => {
  const contentType = resp.headers.get('Content-Type') || ''
  const isJSON = contentType.includes('application/json')
  const body = isJSON ? await resp.json() : await resp.text()
  if (!resp.ok) {
    const message = (body && (body as any).message) || resp.statusText || 'Request failed'
    const error = new Error(message) as Error & { status?: number; body?: unknown }
    error.status = resp.status
    error.body = body
    throw error
  }
  return body as T
}

export const apiClient = {
  async post<T = unknown>(path: string, payload: Record<string, JSONValue>): Promise<T> {
    if (!API_BASE_URL) {
      throw new Error('Backend URL is not configured (set VITE_PORTAL_BACKEND_URL)')
    }
    const headers = { ...defaultHeaders }
    const token = authState.getToken()
    if (token) {
      headers.Authorization = `Bearer ${token}`
    }
    const url = `${API_BASE_URL}${API_PREFIX}${path}`
    const resp = await fetch(url, {
      method: 'POST',
      headers,
      body: JSON.stringify(payload),
    })
    return handleResponse<T>(resp)
  },
}
