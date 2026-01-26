type Size = 'sm' | 'md' | 'lg' | 'xl'

type Props = {
  name: string
  size?: Size
  imageUrl?: string
}

const sizeMap: Record<Size, number> = {
  sm: 28,
  md: 36,
  lg: 48,
  xl: 160,
}

const Avatar = ({ name, size = 'md', imageUrl }: Props) => {
  const initials = name?.trim() ? name.trim().charAt(0).toUpperCase() : '?'
  const dim = sizeMap[size]
  const borderRadius = size === 'xl' ? 14 : 10

  if (imageUrl && imageUrl.trim() !== '') {
    return (
      <div
        className="avatar"
        style={{
          width: dim,
          height: dim,
          borderRadius,
          display: 'flex',
          alignItems: 'center',
          justifyContent: 'center',
          backgroundColor: 'transparent',
          overflow: 'hidden',
        }}
      >
        <img
          src={imageUrl}
          alt={name || 'Avatar'}
          style={{
            maxWidth: '100%',
            maxHeight: '100%',
            width: 'auto',
            height: 'auto',
            borderRadius,
            objectFit: 'scale-down',
            backgroundColor: 'transparent',
            display: 'block',
          }}
          onError={(e) => {
            // Fallback to initials if image fails to load
            const target = e.target as HTMLImageElement
            target.style.display = 'none'
            const parent = target.parentElement
            if (parent) {
              parent.textContent = initials
              parent.style.fontSize = `${Math.round(dim / 2.8)}px`
            }
          }}
        />
      </div>
    )
  }

  return (
    <div
      className="avatar"
      style={{
        width: dim,
        height: dim,
        fontSize: Math.round(dim / 2.8),
      }}
    >
      {initials}
    </div>
  )
}

export default Avatar
