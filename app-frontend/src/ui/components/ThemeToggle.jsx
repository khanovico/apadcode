import PropTypes from 'prop-types'

const ThemeToggle = ({ theme, onToggle }) => {
  return (
    <button className="theme-toggle" type="button" onClick={onToggle}>
      <span aria-hidden="true">{theme === 'light' ? '🌞' : '🌙'}</span>
      <span>{theme === 'light' ? 'Light' : 'Dark'} mode</span>
    </button>
  )
}

ThemeToggle.propTypes = {
  theme: PropTypes.oneOf(['light', 'dark']).isRequired,
  onToggle: PropTypes.func.isRequired,
}

export default ThemeToggle
