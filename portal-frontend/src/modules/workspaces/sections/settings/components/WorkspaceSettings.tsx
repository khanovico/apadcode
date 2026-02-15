import { useEffect, useMemo, useState } from 'react'
import { Workspace, WorkspaceMembership, workspaceApi } from '@modules/workspaces/api'
import { useWorkspaceContext } from '@modules/workspaces/context/WorkspaceContext'
import { useToast } from '@ui/components/ToastContext'
import Button from '@ui/components/Button'
import FormField from '@ui/components/FormField'
import AvatarUpload from '@ui/components/AvatarUpload'
import LoadingState from '@ui/components/LoadingState'

type Props = {
  workspace: WorkspaceMembership
}

const WorkspaceSettings = ({ workspace }: Props) => {
  const { refreshWorkspace } = useWorkspaceContext()
  const [name, setName] = useState(workspace.workspaceName)
  const [slug, setSlug] = useState(workspace.workspaceSlug)
  const [logoUrl, setLogoUrl] = useState('')
  const [saving, setSaving] = useState(false)
  const [uploading, setUploading] = useState(false)
  const [loading, setLoading] = useState(true)
  const { push } = useToast()

  // Baseline for change detection
  const [baseline, setBaseline] = useState({
    name: workspace.workspaceName,
    slug: workspace.workspaceSlug,
    logoUrl: '',
  })

  useEffect(() => {
    const fetchWorkspace = async () => {
      try {
        const ws = await workspaceApi.getWorkspace(workspace.workspaceId)
        setName(ws.name)
        setSlug(ws.slug)
        setLogoUrl(ws.logoUrl || '')
        setBaseline({
          name: ws.name,
          slug: ws.slug,
          logoUrl: ws.logoUrl || '',
        })
      } catch (err: unknown) {
        const msg = err instanceof Error ? err.message : 'Failed to load workspace'
        push(msg, 'error')
      } finally {
        setLoading(false)
      }
    }
    fetchWorkspace()
  }, [workspace.workspaceId, push])

  // Detect changes
  const hasChanges = useMemo(() => {
    return (
      name.trim() !== baseline.name ||
      slug.trim() !== baseline.slug ||
      logoUrl !== baseline.logoUrl
    )
  }, [name, slug, logoUrl, baseline])

  const handleLogoUpload = async (file: File) => {
    setUploading(true)
    try {
      await workspaceApi.uploadWorkspaceLogo(workspace.workspaceId, file)
      const ws = await workspaceApi.getWorkspace(workspace.workspaceId)
      setLogoUrl(ws.logoUrl || '')
      await refreshWorkspace()
      push('Logo uploaded successfully', 'success')
    } catch (err: unknown) {
      const msg = err instanceof Error ? err.message : 'Failed to upload logo'
      push(msg, 'error')
      throw err instanceof Error ? err : new Error(msg)
    } finally {
      setUploading(false)
    }
  }

  const handleLogoRemove = async () => {
    try {
      await workspaceApi.deleteWorkspaceLogo(workspace.workspaceId)
      setLogoUrl('')
      await refreshWorkspace()
      push('Logo removed successfully', 'success')
    } catch (err: unknown) {
      const msg = err instanceof Error ? err.message : 'Failed to remove logo'
      push(msg, 'error')
    }
  }

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault()
    if (!hasChanges) return

    setSaving(true)
    try {
      const payload: { name?: string; slug?: string } = {}
      if (name.trim() !== baseline.name) {
        payload.name = name.trim()
      }
      if (slug.trim() !== baseline.slug) {
        payload.slug = slug.trim()
      }

      if (Object.keys(payload).length > 0) {
        await workspaceApi.updateWorkspace(workspace.workspaceId, payload)
      }

      push('Workspace settings updated successfully', 'success')
      setBaseline({
        name: name.trim(),
        slug: slug.trim(),
        logoUrl: logoUrl,
      })
      await refreshWorkspace()
    } catch (err: unknown) {
      const msg = err instanceof Error ? err.message : 'Failed to update workspace settings'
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
            <h2 style={{ margin: '6px 0' }}>Workspace settings</h2>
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
            <h2 style={{ margin: '6px 0' }}>Workspace settings</h2>
            <p className="helper">Manage your workspace profile and settings.</p>
          </div>
          <div className="settings-avatar-desktop">
            <AvatarUpload
              name={name || workspace.workspaceName}
              imageUrl={logoUrl || undefined}
              onUpload={handleLogoUpload}
              onRemove={handleLogoRemove}
              uploading={uploading}
              size="xl"
            />
          </div>
        </div>
        <div className="settings-avatar-mobile">
          <AvatarUpload
            name={name || workspace.workspaceName}
            imageUrl={logoUrl || undefined}
            onUpload={handleLogoUpload}
            onRemove={handleLogoRemove}
            uploading={uploading}
            size="xl"
          />
        </div>
      </div>

      <form className="form-stack" onSubmit={handleSubmit} style={{ marginTop: 24 }}>

        <FormField
          label="Workspace name"
          name="name"
          value={name}
          onChange={(e) => setName(e.target.value)}
          placeholder="My Workspace"
          helper="The display name for your workspace."
        />

        <FormField
          label="Workspace slug"
          name="slug"
          value={slug}
          onChange={(e) => setSlug(e.target.value)}
          placeholder="my-workspace"
          helper="The URL-friendly identifier for your workspace. Only lowercase letters, numbers, and hyphens."
        />

        <div className="actions">
          <Button type="submit" variant="primary" disabled={saving || !hasChanges}>
            {saving ? 'Saving...' : 'Save changes'}
          </Button>
        </div>
      </form>
    </div>
  )
}

export default WorkspaceSettings
