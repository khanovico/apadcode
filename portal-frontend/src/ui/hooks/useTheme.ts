import { useEffect, useState } from 'react'

const STORAGE_KEY = 'portal-theme'
const THEMES = ['light', 'dark']

const getPreferredTheme = () => {
  const stored = localStorage.getItem(STORAGE_KEY)
  if (stored && THEMES.includes(stored)) return stored
  if (window.matchMedia && window.matchMedia('(prefers-color-scheme: dark)').matches) {
    return 'dark'
  }
  return 'light'
}

const applyTheme = (theme) => {
  const body = document.body
  const root = document.documentElement
  THEMES.forEach((t) => {
    body.classList.remove(`theme-${t}`)
    root.classList.remove(`theme-${t}`)
  })
  body.classList.add(`theme-${theme}`)
  root.classList.add(`theme-${theme}`)
  body.setAttribute('data-color-mode', theme)
  root.setAttribute('data-color-mode', theme)
}

export const useTheme = () => {
  const [theme, setTheme] = useState<string>(getPreferredTheme)

  useEffect(() => {
    applyTheme(theme)
    localStorage.setItem(STORAGE_KEY, theme)
  }, [theme])

  const toggle = () => setTheme((prev) => (prev === 'light' ? 'dark' : 'light'))

  return { theme, setTheme, toggle }
}
