import PropTypes from 'prop-types'
import { useTheme } from '../hooks/useTheme'

const ThemeToggle = ({ theme: themeProp, onToggle }) => {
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

ThemeToggle.propTypes = {
  theme: PropTypes.oneOf(['light', 'dark']),
  onToggle: PropTypes.func,
}

export default ThemeToggle
