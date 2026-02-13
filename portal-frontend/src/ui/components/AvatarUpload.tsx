import { type ChangeEvent, type PointerEvent as ReactPointerEvent, useEffect, useMemo, useRef, useState } from 'react'
import Avatar from './Avatar'
import IconButton from './IconButton'
import Icon from './Icon'
import ConfirmDialog from './ConfirmDialog'
import Button from './Button'

type Props = {
  name: string
  imageUrl?: string
  onUpload: (file: File) => Promise<void>
  onRemove: () => Promise<void>
  uploading?: boolean
  size?: 'sm' | 'md' | 'lg' | 'xl'
}

type CropOffset = { x: number; y: number }
type PendingCropImage = {
  objectUrl: string
  fileName: string
  mimeType: string
  fileSize: number
  width: number
  height: number
}
type DragState = {
  pointerId: number
  startX: number
  startY: number
  startOffset: CropOffset
}

const VALID_TYPES = ['image/jpeg', 'image/jpg', 'image/png', 'image/gif', 'image/webp']
const MAX_FILE_SIZE_BYTES = 5 * 1024 * 1024
const SIZE_REGULARIZATION_THRESHOLD_BYTES = 1 * 1024 * 1024
const CROP_VIEWPORT_PX = 280
const MIN_ZOOM = 1
const MAX_ZOOM = 3
const STANDARD_OUTPUT_PX = 720
const REGULARIZED_OUTPUT_PX = 512

const clamp = (value: number, min: number, max: number) => Math.min(max, Math.max(min, value))

const canvasToBlob = (canvas: HTMLCanvasElement, mimeType: string, quality?: number): Promise<Blob> =>
  new Promise((resolve, reject) => {
    canvas.toBlob(
      (blob) => {
        if (!blob) {
          reject(new Error('Failed to process image'))
          return
        }
        resolve(blob)
      },
      mimeType,
      quality,
    )
  })

const loadImageForCrop = (file: File): Promise<PendingCropImage> =>
  new Promise((resolve, reject) => {
    const objectUrl = URL.createObjectURL(file)
    const image = new Image()
    image.onload = () => {
      resolve({
        objectUrl,
        fileName: file.name,
        mimeType: file.type,
        fileSize: file.size,
        width: image.naturalWidth || image.width,
        height: image.naturalHeight || image.height,
      })
    }
    image.onerror = () => {
      URL.revokeObjectURL(objectUrl)
      reject(new Error('Unable to read the selected image'))
    }
    image.src = objectUrl
  })

const loadImageFromUrl = (url: string): Promise<HTMLImageElement> =>
  new Promise((resolve, reject) => {
    const image = new Image()
    image.onload = () => resolve(image)
    image.onerror = () => reject(new Error('Failed to load image for processing'))
    image.src = url
  })

const outputFileName = (sourceName: string, mimeType: string) => {
  const baseName = sourceName.replace(/\.[^/.]+$/, '') || 'image'
  if (mimeType === 'image/png') return `${baseName}.png`
  if (mimeType === 'image/webp') return `${baseName}.webp`
  return `${baseName}.jpg`
}

const AvatarUpload = ({ name, imageUrl, onUpload, onRemove, uploading = false, size = 'xl' }: Props) => {
  const fileInputRef = useRef<HTMLInputElement>(null)
  const dragRef = useRef<DragState | null>(null)
  const [hovering, setHovering] = useState(false)
  const [pendingRemove, setPendingRemove] = useState(false)
  const [removing, setRemoving] = useState(false)
  const [pendingCrop, setPendingCrop] = useState<PendingCropImage | null>(null)
  const [cropZoom, setCropZoom] = useState(MIN_ZOOM)
  const [cropOffset, setCropOffset] = useState<CropOffset>({ x: 0, y: 0 })
  const [cropSaving, setCropSaving] = useState(false)
  const [cropDragging, setCropDragging] = useState(false)
  const [cropError, setCropError] = useState('')

  const resetFileInput = () => {
    if (fileInputRef.current) {
      fileInputRef.current.value = ''
    }
  }

  const clearPendingCrop = () => {
    if (pendingCrop?.objectUrl) URL.revokeObjectURL(pendingCrop.objectUrl)
    setPendingCrop(null)
    setCropZoom(MIN_ZOOM)
    setCropOffset({ x: 0, y: 0 })
    setCropError('')
    setCropSaving(false)
    setCropDragging(false)
    dragRef.current = null
    resetFileInput()
  }

  useEffect(() => {
    return () => {
      if (pendingCrop?.objectUrl) URL.revokeObjectURL(pendingCrop.objectUrl)
    }
  }, [pendingCrop])

  const baseScale = useMemo(() => {
    if (!pendingCrop) return 1
    return Math.max(CROP_VIEWPORT_PX / pendingCrop.width, CROP_VIEWPORT_PX / pendingCrop.height)
  }, [pendingCrop])

  const displayedWidth = pendingCrop ? pendingCrop.width * baseScale * cropZoom : 0
  const displayedHeight = pendingCrop ? pendingCrop.height * baseScale * cropZoom : 0

  useEffect(() => {
    if (!pendingCrop) return
    setCropOffset((prev) => {
      const maxX = Math.max(0, (displayedWidth - CROP_VIEWPORT_PX) / 2)
      const maxY = Math.max(0, (displayedHeight - CROP_VIEWPORT_PX) / 2)
      const next = {
        x: clamp(prev.x, -maxX, maxX),
        y: clamp(prev.y, -maxY, maxY),
      }
      if (next.x === prev.x && next.y === prev.y) return prev
      return next
    })
  }, [displayedWidth, displayedHeight, pendingCrop])

  const handleFileSelect = async (e: ChangeEvent<HTMLInputElement>) => {
    const file = e.target.files?.[0]
    if (!file) return

    if (!VALID_TYPES.includes(file.type)) {
      alert('Invalid file type. Please select an image file (JPEG, PNG, GIF, or WebP).')
      resetFileInput()
      return
    }

    if (file.size > MAX_FILE_SIZE_BYTES) {
      alert('File too large. Maximum size is 5MB.')
      resetFileInput()
      return
    }

    try {
      const loaded = await loadImageForCrop(file)
      if (pendingCrop?.objectUrl) URL.revokeObjectURL(pendingCrop.objectUrl)
      setPendingCrop(loaded)
      setCropZoom(MIN_ZOOM)
      setCropOffset({ x: 0, y: 0 })
      setCropError('')
    } catch (err) {
      const message = err instanceof Error ? err.message : 'Failed to read image'
      alert(message)
      resetFileInput()
    }
  }

  const applyCropAndUpload = async () => {
    if (!pendingCrop) return

    setCropSaving(true)
    setCropError('')
    try {
      const image = await loadImageFromUrl(pendingCrop.objectUrl)
      const sourceW = (CROP_VIEWPORT_PX / displayedWidth) * pendingCrop.width
      const sourceH = (CROP_VIEWPORT_PX / displayedHeight) * pendingCrop.height
      const imageLeft = (CROP_VIEWPORT_PX - displayedWidth) / 2 + cropOffset.x
      const imageTop = (CROP_VIEWPORT_PX - displayedHeight) / 2 + cropOffset.y
      const sourceX = clamp((-imageLeft / displayedWidth) * pendingCrop.width, 0, pendingCrop.width - sourceW)
      const sourceY = clamp((-imageTop / displayedHeight) * pendingCrop.height, 0, pendingCrop.height - sourceH)

      const shouldRegularize = pendingCrop.fileSize > SIZE_REGULARIZATION_THRESHOLD_BYTES
      const outputSize = shouldRegularize ? REGULARIZED_OUTPUT_PX : STANDARD_OUTPUT_PX
      const canvas = document.createElement('canvas')
      canvas.width = outputSize
      canvas.height = outputSize

      const context = canvas.getContext('2d')
      if (!context) throw new Error('Failed to prepare image canvas')

      context.imageSmoothingEnabled = true
      context.imageSmoothingQuality = 'high'
      context.drawImage(image, sourceX, sourceY, sourceW, sourceH, 0, 0, outputSize, outputSize)

      let outputMime: 'image/jpeg' | 'image/png' | 'image/webp'
      if (shouldRegularize) {
        outputMime = 'image/webp'
      } else if (pendingCrop.mimeType === 'image/png') {
        outputMime = 'image/png'
      } else if (pendingCrop.mimeType === 'image/webp') {
        outputMime = 'image/webp'
      } else {
        outputMime = 'image/jpeg'
      }

      let blob = await canvasToBlob(canvas, outputMime, outputMime === 'image/png' ? undefined : 0.9)
      if (shouldRegularize && blob.size > SIZE_REGULARIZATION_THRESHOLD_BYTES) {
        outputMime = 'image/jpeg'
        blob = await canvasToBlob(canvas, outputMime, 0.78)
      }

      const processedFile = new File([blob], outputFileName(pendingCrop.fileName, outputMime), { type: outputMime })
      await onUpload(processedFile)
      clearPendingCrop()
    } catch (err) {
      const message = err instanceof Error ? err.message : 'Failed to process image'
      setCropError(message)
    } finally {
      setCropSaving(false)
    }
  }

  const handleCropPointerDown = (event: ReactPointerEvent<HTMLDivElement>) => {
    if (!pendingCrop || uploading || cropSaving) return
    event.currentTarget.setPointerCapture(event.pointerId)
    dragRef.current = {
      pointerId: event.pointerId,
      startX: event.clientX,
      startY: event.clientY,
      startOffset: cropOffset,
    }
    setCropDragging(true)
  }

  const handleCropPointerMove = (event: ReactPointerEvent<HTMLDivElement>) => {
    if (!pendingCrop || !dragRef.current || dragRef.current.pointerId !== event.pointerId) return

    const maxX = Math.max(0, (displayedWidth - CROP_VIEWPORT_PX) / 2)
    const maxY = Math.max(0, (displayedHeight - CROP_VIEWPORT_PX) / 2)
    const deltaX = event.clientX - dragRef.current.startX
    const deltaY = event.clientY - dragRef.current.startY

    setCropOffset({
      x: clamp(dragRef.current.startOffset.x + deltaX, -maxX, maxX),
      y: clamp(dragRef.current.startOffset.y + deltaY, -maxY, maxY),
    })
  }

  const handleCropPointerUp = (event: ReactPointerEvent<HTMLDivElement>) => {
    if (dragRef.current?.pointerId !== event.pointerId) return
    if (event.currentTarget.hasPointerCapture(event.pointerId)) {
      event.currentTarget.releasePointerCapture(event.pointerId)
    }
    dragRef.current = null
    setCropDragging(false)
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
      {pendingCrop ? (
        <div className="dialog-backdrop" role="dialog" aria-modal="true" aria-label="Crop image">
          <div className="dialog-card avatar-crop-card">
            <div className="avatar-crop-header">
              <h3>Adjust image</h3>
              <p className="helper">
                Drag to reposition and zoom to crop. Files larger than 1MB are automatically optimized before upload.
              </p>
            </div>
            <div className="avatar-crop-body">
              <div
                className={`avatar-crop-viewport ${cropDragging ? 'dragging' : ''}`}
                onPointerDown={handleCropPointerDown}
                onPointerMove={handleCropPointerMove}
                onPointerUp={handleCropPointerUp}
                onPointerCancel={handleCropPointerUp}
              >
                <img
                  src={pendingCrop.objectUrl}
                  alt="Crop preview"
                  className="avatar-crop-image"
                  style={{
                    width: displayedWidth,
                    height: displayedHeight,
                    transform: `translate(calc(-50% + ${cropOffset.x}px), calc(-50% + ${cropOffset.y}px))`,
                  }}
                />
              </div>
              <label className="field avatar-crop-zoom">
                <span>Zoom</span>
                <input
                  type="range"
                  min={MIN_ZOOM}
                  max={MAX_ZOOM}
                  step={0.01}
                  value={cropZoom}
                  onChange={(event) => setCropZoom(Number(event.target.value))}
                  disabled={cropSaving || uploading}
                />
              </label>
              {cropError ? <p className="helper avatar-crop-error">{cropError}</p> : null}
            </div>
            <div className="avatar-crop-actions">
              <Button variant="ghost" className="small" onClick={clearPendingCrop} disabled={cropSaving || uploading}>
                Cancel
              </Button>
              <Button variant="primary" className="small" onClick={applyCropAndUpload} disabled={cropSaving || uploading}>
                {cropSaving || uploading ? 'Uploading...' : 'Apply & upload'}
              </Button>
            </div>
          </div>
        </div>
      ) : null}
    </>
  )
}

export default AvatarUpload
