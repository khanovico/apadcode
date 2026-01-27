/**
 * Ensures the URL has a protocol (http:// or https://)
 * If missing, prepends http://
 */
export const ensureUrlProtocol = (url: string): string => {
  if (!url) return 'http://localhost:8080';
  
  // If URL already has protocol, return as is
  if (url.startsWith('http://') || url.startsWith('https://')) {
    return url;
  }
  
  // Otherwise, prepend http://
  return `http://${url}`;
};

/**
 * Gets the API base URL from environment variables
 * Falls back to http://localhost:8080 if not set
 */
export const getApiBaseUrl = (): string => {
  const url = import.meta.env.VITE_API_BASE_URL || 'http://localhost:8080';
  return ensureUrlProtocol(url);
};

export const getPanelApiBaseUrl = (): string => {
  const url = import.meta.env.VITE_PANEL_API_BASE_URL || import.meta.env.VITE_API_BASE_URL || 'http://localhost:8080';
  return ensureUrlProtocol(url);
};

export const getPortalApiBaseUrl = (): string => {
  const url = import.meta.env.VITE_PORTAL_API_BASE_URL || import.meta.env.VITE_API_BASE_URL || 'http://localhost:8080';
  return ensureUrlProtocol(url);
};

/**
 * Builds a full API URL from a path
 */
export const buildApiUrl = (path: string, baseUrl?: string): string => {
  const base = baseUrl || getApiBaseUrl();
  const cleanPath = path.startsWith('/') ? path : `/${path}`;
  return `${base}${cleanPath}`;
};

/**
 * Builds query string from an object
 */
export const buildQueryString = (params: Record<string, string | number | boolean | undefined>): string => {
  const searchParams = new URLSearchParams();
  Object.entries(params).forEach(([key, value]) => {
    if (value !== undefined && value !== null) {
      searchParams.append(key, String(value));
    }
  });
  const queryString = searchParams.toString();
  return queryString ? `?${queryString}` : '';
};

/**
 * Common headers for API requests
 */
const getDefaultHeaders = (): HeadersInit => ({
  'Content-Type': 'application/json',
});

/**
 * Handles API response and throws appropriate errors
 */
const handleResponse = async <T>(response: Response, errorMessage?: string): Promise<T> => {
  if (!response.ok) {
    const errorText = await response.text().catch(() => response.statusText);
    throw new Error(errorMessage || `API request failed: ${response.status} ${errorText}`);
  }
  
  const contentType = response.headers.get('content-type');
  if (contentType && contentType.includes('application/json')) {
    return response.json();
  }
  
  return response.text() as unknown as T;
};

/**
 * GET request utility
 */
export const apiGet = async <T>(
  path: string,
  params?: Record<string, string | number | boolean | undefined>,
  options?: RequestInit & { baseUrl?: string }
): Promise<T> => {
  const queryString = params ? buildQueryString(params) : '';
  const url = buildApiUrl(path, options?.baseUrl) + queryString;
  const { baseUrl: _baseUrl, ...fetchOptions } = options || {};
  
  const response = await fetch(url, {
    method: 'GET',
    headers: getDefaultHeaders(),
    ...fetchOptions,
  });
  
  return handleResponse<T>(response, `Failed to fetch from ${path}`);
};

/**
 * POST request utility
 */
export const apiPost = async <T>(
  path: string,
  body?: unknown,
  options?: RequestInit & { baseUrl?: string }
): Promise<T> => {
  const url = buildApiUrl(path, options?.baseUrl);
  const { baseUrl: _baseUrl, ...fetchOptions } = options || {};
  
  const response = await fetch(url, {
    method: 'POST',
    headers: getDefaultHeaders(),
    body: body ? JSON.stringify(body) : undefined,
    ...fetchOptions,
  });
  
  return handleResponse<T>(response, `Failed to post to ${path}`);
};

/**
 * PUT request utility
 */
export const apiPut = async <T>(
  path: string,
  body?: unknown,
  options?: RequestInit & { baseUrl?: string }
): Promise<T> => {
  const url = buildApiUrl(path, options?.baseUrl);
  const { baseUrl: _baseUrl, ...fetchOptions } = options || {};
  
  const response = await fetch(url, {
    method: 'PUT',
    headers: getDefaultHeaders(),
    body: body ? JSON.stringify(body) : undefined,
    ...fetchOptions,
  });
  
  return handleResponse<T>(response, `Failed to put to ${path}`);
};

/**
 * PATCH request utility
 */
export const apiPatch = async <T>(
  path: string,
  body?: unknown,
  options?: RequestInit & { baseUrl?: string }
): Promise<T> => {
  const url = buildApiUrl(path, options?.baseUrl);
  const { baseUrl: _baseUrl, ...fetchOptions } = options || {};
  
  const response = await fetch(url, {
    method: 'PATCH',
    headers: getDefaultHeaders(),
    body: body ? JSON.stringify(body) : undefined,
    ...fetchOptions,
  });
  
  return handleResponse<T>(response, `Failed to patch ${path}`);
};

/**
 * DELETE request utility
 */
export const apiDelete = async <T = void>(
  path: string,
  options?: RequestInit & { baseUrl?: string }
): Promise<T> => {
  const url = buildApiUrl(path, options?.baseUrl);
  const { baseUrl: _baseUrl, ...fetchOptions } = options || {};
  
  const response = await fetch(url, {
    method: 'DELETE',
    headers: getDefaultHeaders(),
    ...fetchOptions,
  });
  
  return handleResponse<T>(response, `Failed to delete ${path}`);
};
