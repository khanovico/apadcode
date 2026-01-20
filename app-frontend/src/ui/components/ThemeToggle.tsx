import { useTheme } from '../hooks/useTheme'

type Props = {
  theme?: 'light' | 'dark'
  onToggle?: () => void
}

const ThemeToggle = ({ theme: themeProp, onToggle }: Props) => {
  const themeState = useTheme()
  const theme = themeProp || themeState?.theme
  const toggle = onToggle || themeState?.toggle

  if (!theme || !toggle) {
    return null
  }

  return (
    <button className="theme-toggle" type="button" onClick={toggle}>
      <span aria-hidden="true">{theme === 'light' ? '🌞' : '🌙'}</span>
      <span>{theme === 'light' ? 'Light' : 'Dark'} mode</span>
    </button>
  )
}

export default ThemeToggle
