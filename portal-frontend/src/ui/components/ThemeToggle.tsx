import Icon from './Icon'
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

  const nextTheme = theme === 'light' ? 'dark' : 'light'

  return (
    <button
      className={`theme-toggle ${theme === 'dark' ? 'is-dark' : 'is-light'}`}
      type="button"
      onClick={toggle}
      aria-label={`Switch to ${nextTheme} theme`}
      aria-pressed={theme === 'dark'}
      title={`Switch to ${nextTheme} theme`}
    >
      <span className="theme-toggle-option theme-toggle-option-light" aria-hidden="true">
        <Icon name="sun" className="theme-toggle-icon" />
      </span>
      <span className="theme-toggle-option theme-toggle-option-dark" aria-hidden="true">
        <Icon name="moon" className="theme-toggle-icon" />
      </span>
    </button>
  )
}

export default ThemeToggle
