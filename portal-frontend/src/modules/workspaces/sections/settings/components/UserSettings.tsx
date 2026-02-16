import { useEffect, useMemo, useState } from 'react'
import { API_PATHS } from '@consts/apiPaths'
import { apiClient } from '@lib/apiClient'
import { workspaceApi } from '@modules/workspaces/api'
import { useWorkspaceContext } from '@modules/workspaces/context/WorkspaceContext'
import { useToast } from '@ui/components/ToastContext'
import Button from '@ui/components/Button'
import FormField from '@ui/components/FormField'
import Input from '@ui/components/Input'
import AvatarUpload from '@ui/components/AvatarUpload'
import LoadingState from '@ui/components/LoadingState'

type User = {
  id: string
  email: string
  name: string
  avatarUrl?: string
}

const UserSettings = () => {
  const [name, setName] = useState('')
  const [email, setEmail] = useState('')
  const [avatarUrl, setAvatarUrl] = useState('')
  const [newPassword, setNewPassword] = useState('')
  const [confirmPassword, setConfirmPassword] = useState('')
  const [saving, setSaving] = useState(false)
  const [uploading, setUploading] = useState(false)
  const [loading, setLoading] = useState(true)
  const { push } = useToast()
  const { refreshUser } = useWorkspaceContext()

  // Baseline for change detection
  const [baseline, setBaseline] = useState({ name: '', avatarUrl: '', password: '' })

  useEffect(() => {
    const fetchUser = async () => {
      try {
        const response = await apiClient.get<{ user: User }>(`${API_PATHS.AUTH}/me`)
        if (response.user) {
          setName(response.user.name || '')
          setEmail(response.user.email || '')
          // avatarUrl is already a presigned URL from the backend
          setAvatarUrl(response.user.avatarUrl || '')
          setBaseline({
            name: response.user.name || '',
            avatarUrl: response.user.avatarUrl || '',
            password: '',
          })
        }
      } catch (err: unknown) {
        const msg = err instanceof Error ? err.message : 'Failed to load user data'
        push(msg, 'error')
      } finally {
        setLoading(false)
      }
    }
    fetchUser()
  }, [push])

  // Detect changes
  const hasChanges = useMemo(() => {
    return (
      name.trim() !== baseline.name ||
      avatarUrl !== baseline.avatarUrl ||
      (newPassword !== '' && confirmPassword !== '')
    )
  }, [name, avatarUrl, newPassword, confirmPassword, baseline])

  const handleAvatarUpload = async (file: File) => {
    setUploading(true)
    try {
      await workspaceApi.uploadUserAvatar(file)
      const response = await apiClient.get<{ user: User }>(`${API_PATHS.AUTH}/me`)
      if (response.user) {
        setAvatarUrl(response.user.avatarUrl || '')
      }
      await refreshUser()
      push('Avatar uploaded successfully', 'success')
    } catch (err: unknown) {
      const msg = err instanceof Error ? err.message : 'Failed to upload avatar'
      push(msg, 'error')
      throw err instanceof Error ? err : new Error(msg)
    } finally {
      setUploading(false)
    }
  }

  const handleAvatarRemove = async () => {
    try {
      await workspaceApi.deleteUserAvatar()
      setAvatarUrl('')
      await refreshUser()
      push('Avatar removed successfully', 'success')
    } catch (err: unknown) {
      const msg = err instanceof Error ? err.message : 'Failed to remove avatar'
      push(msg, 'error')
    }
  }

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault()
    if (!hasChanges) return

    setSaving(true)
    try {
      const payload: { name?: string; password?: string } = {}

      if (name.trim() !== baseline.name) {
        payload.name = name.trim()
      }

      if (newPassword.trim() !== '') {
        if (newPassword.length < 8) {
          push('Password must be at least 8 characters', 'error')
          setSaving(false)
          return
        }
        if (newPassword !== confirmPassword) {
          push('New password and confirmation do not match', 'error')
          setSaving(false)
          return
        }
        payload.password = newPassword
      }

      if (Object.keys(payload).length > 0) {
        await workspaceApi.updateUser(payload)
      }

      push('User settings updated successfully', 'success')
      setBaseline({
        name: name.trim(),
        avatarUrl: avatarUrl,
        password: '',
      })
      setNewPassword('')
      setConfirmPassword('')
      if (name.trim() !== baseline.name) {
        await refreshUser()
      }
    } catch (err: unknown) {
      const msg = err instanceof Error ? err.message : 'Failed to update user settings'
      push(msg, 'error')
    } finally {
      setSaving(false)
    }
  }

  if (loading) {
    return (
      <div className="panel">
        <div className="panel-header">
          <div>
            <div className="eyebrow">Settings</div>
            <h2 style={{ margin: '6px 0' }}>User settings</h2>
            <LoadingState message="Loading..." variant="inline" />
          </div>
        </div>
      </div>
    )
  }

  return (
    <div className="panel">
      <div className="panel-header settings-header">
        <div className="settings-header-content">
          <div>
            <div className="eyebrow">Settings</div>
            <h2 style={{ margin: '6px 0' }}>User settings</h2>
            <p className="helper">Manage your personal profile and account settings.</p>
          </div>
          <div className="settings-avatar-desktop">
            <AvatarUpload
              name={name || 'User'}
              imageUrl={avatarUrl || undefined}
              onUpload={handleAvatarUpload}
              onRemove={handleAvatarRemove}
              uploading={uploading}
              size="xl"
            />
          </div>
        </div>
        <div className="settings-avatar-mobile">
          <AvatarUpload
            name={name || 'User'}
            imageUrl={avatarUrl || undefined}
            onUpload={handleAvatarUpload}
            onRemove={handleAvatarRemove}
            uploading={uploading}
            size="xl"
          />
        </div>
      </div>

      <form className="form-stack" onSubmit={handleSubmit} style={{ marginTop: 24 }}>

        <FormField
          label="Full name"
          name="name"
          value={name}
          onChange={(e) => setName(e.target.value)}
          placeholder="Your name"
          helper="Your display name."
        />

        <div className="field">
          <label>Email</label>
          <Input type="email" value={email} disabled style={{ opacity: 0.6 }} />
          <div className="helper">Email cannot be changed. Contact support if you need to update your email.</div>
        </div>

        <div style={{ marginTop: 0, paddingTop: 0, borderTop: '1px solid var(--border-soft)' }}>
          <h3 style={{ marginBottom: 16 }}>Change password</h3>
          <FormField
            label="New password"
            name="newPassword"
            type="password"
            value={newPassword}
            onChange={(e) => setNewPassword(e.target.value)}
            placeholder="••••••••"
            helper="Leave empty to keep current password. Minimum 8 characters."
          />
          <FormField
            label="Confirm new password"
            name="confirmPassword"
            type="password"
            value={confirmPassword}
            onChange={(e) => setConfirmPassword(e.target.value)}
            placeholder="••••••••"
          />
        </div>

        <div className="actions">
          <Button type="submit" variant="primary" disabled={saving || !hasChanges}>
            {saving ? 'Saving...' : 'Save changes'}
          </Button>
        </div>
      </form>
    </div>
  )
}

export default UserSettings
