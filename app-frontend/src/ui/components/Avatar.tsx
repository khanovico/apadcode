type Size = 'sm' | 'md' | 'lg' | 'xl'

type Props = {
  name: string
  size?: Size
}

const sizeMap: Record<Size, number> = {
  sm: 28,
  md: 36,
  lg: 48,
  xl: 160,
}

const Avatar = ({ name, size = 'md' }: Props) => {
  const initials = name?.trim() ? name.trim().charAt(0).toUpperCase() : '?'
  const dim = sizeMap[size]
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
