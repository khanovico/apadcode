import { useRef, useState } from 'react'
import Avatar from './Avatar'
import IconButton from './IconButton'
import Icon from './Icon'
import ConfirmDialog from './ConfirmDialog'

type Props = {
  name: string
  imageUrl?: string
  onUpload: (file: File) => Promise<void>
  onRemove: () => Promise<void>
  uploading?: boolean
  size?: 'sm' | 'md' | 'lg' | 'xl'
}

const AvatarUpload = ({ name, imageUrl, onUpload, onRemove, uploading = false, size = 'xl' }: Props) => {
  const fileInputRef = useRef<HTMLInputElement>(null)
  const [hovering, setHovering] = useState(false)
  const [pendingRemove, setPendingRemove] = useState(false)
  const [removing, setRemoving] = useState(false)

  const handleFileSelect = async (e: React.ChangeEvent<HTMLInputElement>) => {
    const file = e.target.files?.[0]
    if (!file) return

    // Validate file type
    const validTypes = ['image/jpeg', 'image/jpg', 'image/png', 'image/gif', 'image/webp']
    if (!validTypes.includes(file.type)) {
      alert('Invalid file type. Please select an image file (JPEG, PNG, GIF, or WebP).')
      return
    }

    // Validate file size (5MB)
    if (file.size > 5 * 1024 * 1024) {
      alert('File too large. Maximum size is 5MB.')
      return
    }

    await onUpload(file)
    // Reset input
    if (fileInputRef.current) {
      fileInputRef.current.value = ''
    }
  }

  const handleRemove = async () => {
    setRemoving(true)
    try {
      await onRemove()
      setPendingRemove(false)
    } catch (err) {
      // Error handling is done in parent
    } finally {
      setRemoving(false)
    }
  }

  return (
    <>
      <div
        style={{ position: 'relative', display: 'inline-block' }}
        onMouseEnter={() => setHovering(true)}
        onMouseLeave={() => setHovering(false)}
      >
        {imageUrl ? (
          <div
            style={{
              width: size === 'sm' ? 28 : size === 'md' ? 36 : size === 'lg' ? 64 : 160,
              height: size === 'sm' ? 28 : size === 'md' ? 36 : size === 'lg' ? 64 : 160,
              borderRadius: size === 'xl' ? 14 : 12,
              display: 'flex',
              alignItems: 'center',
              justifyContent: 'center',
              backgroundColor: 'transparent',
            }}
          >
            <img
              src={imageUrl}
              alt={name}
              style={{
                maxWidth: '100%',
                maxHeight: '100%',
                width: 'auto',
                height: 'auto',
                borderRadius: size === 'xl' ? 14 : 12,
                objectFit: 'scale-down',
                backgroundColor: 'transparent',
                display: 'block',
              }}
            />
          </div>
        ) : (
          <Avatar name={name} size={size} />
        )}
        <div
          className="avatar-overlay"
          style={{
            position: 'absolute',
            top: 0,
            left: 0,
            right: 0,
            bottom: 0,
            backgroundColor: 'rgba(0, 0, 0, 0.6)',
            borderRadius: size === 'xl' ? 14 : 12,
            display: 'flex',
            alignItems: 'center',
            justifyContent: 'center',
            gap: 8,
            opacity: hovering ? 1 : 0,
            transition: 'opacity 0.2s ease-in-out',
            pointerEvents: hovering ? 'auto' : 'none',
            visibility: hovering ? 'visible' : 'hidden',
          }}
        >
          <IconButton
            icon={<Icon name="edit" />}
            label="Edit"
            variant="ghost"
            className="icon-button-plain"
            onClick={() => fileInputRef.current?.click()}
            disabled={uploading}
          />
          {imageUrl && (
            <IconButton
              icon={<Icon name="trash" />}
              label="Remove"
              variant="ghost"
              className="icon-button-plain"
              onClick={() => setPendingRemove(true)}
              disabled={uploading || removing}
            />
          )}
        </div>
        {uploading && (
          <div
            style={{
              position: 'absolute',
              top: 0,
              left: 0,
              right: 0,
              bottom: 0,
              backgroundColor: 'rgba(0, 0, 0, 0.6)',
              borderRadius: size === 'xl' ? 14 : 12,
              display: 'flex',
              alignItems: 'center',
              justifyContent: 'center',
              color: 'white',
            }}
          >
            Uploading...
          </div>
        )}
      </div>
      <input
        ref={fileInputRef}
        type="file"
        accept="image/jpeg,image/jpg,image/png,image/gif,image/webp"
        style={{ display: 'none' }}
        onChange={handleFileSelect}
      />
      <ConfirmDialog
        open={pendingRemove}
        title="Delete image?"
        description="Are you sure you want to remove this image? This action cannot be undone."
        primaryLabel="Yes"
        secondaryLabel="No"
        cancelLabel=""
        primaryVariant="danger"
        onPrimary={handleRemove}
        onSecondary={() => setPendingRemove(false)}
        onClose={() => setPendingRemove(false)}
        primaryDisabled={removing}
        secondaryDisabled={removing}
      />
    </>
  )
}

export default AvatarUpload

