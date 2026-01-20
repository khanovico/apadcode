const TOKEN_KEY = 'portal_auth_token'

let cachedToken = ''

const loadToken = () => {
  if (typeof localStorage === 'undefined') return ''
  const stored = localStorage.getItem(TOKEN_KEY)
  cachedToken = stored || ''
  return cachedToken
}

const saveToken = (token: string) => {
  cachedToken = token
  if (typeof localStorage === 'undefined') return
  if (token) {
    localStorage.setItem(TOKEN_KEY, token)
  } else {
    localStorage.removeItem(TOKEN_KEY)
  }
}

loadToken()

export const authState = {
  getToken: () => cachedToken,
  setToken: (token: string) => saveToken(token),
  clear: () => saveToken(''),
}
