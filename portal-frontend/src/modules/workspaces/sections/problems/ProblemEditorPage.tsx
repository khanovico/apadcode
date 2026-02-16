import { useCallback, useEffect, useState } from 'react'
import { Link, useNavigate, useOutletContext, useParams, useSearchParams } from 'react-router-dom'
import MDEditor from '@uiw/react-md-editor'
import Split from 'react-split'
import { WORKSPACE_ROUTES } from '@consts/routePaths'
import { WorkspaceMembership } from '@modules/workspaces/api'
import { useWorkspaceBreadcrumb } from '@modules/workspaces/context/BreadcrumbContext'
import Button from '@ui/components/Button'
import ConfirmDialog from '@ui/components/ConfirmDialog'
import Dropdown from '@ui/components/Dropdown'
import Icon from '@ui/components/Icon'
import IconButton from '@ui/components/IconButton'
import LoadingState from '@ui/components/LoadingState'
import { useToast } from '@ui/components/ToastContext'
import ProblemLanguagesSection from './components/ProblemLanguagesSection'
import ProblemPreview from './components/ProblemPreview'
import SamplesEditor from './components/SamplesEditor'
import TagInput from './components/TagInput'
import useProblemEditor from './hooks/useProblemEditor'

type OutletCtx = { workspace: WorkspaceMembership }

const ProblemEditorPage = () => {
  const { workspace } = useOutletContext<OutletCtx>()
  const { problemId } = useParams()
  const { push } = useToast()
  const navigate = useNavigate()
  const [searchParams, setSearchParams] = useSearchParams()
  const breadcrumb = useWorkspaceBreadcrumb()
  const [confirmAction, setConfirmAction] = useState<'publish' | 'draft' | null>(null)
  const listPath = WORKSPACE_ROUTES.problemsList(workspace.workspaceId)
  const getEditorPath = useCallback(
    (id?: string) => WORKSPACE_ROUTES.problemsEditor(workspace.workspaceId, id),
    [workspace.workspaceId],
  )

  const {
    isNew,
    title,
    status,
    version,
    difficulty,
    tags,
    tagInput,
    timeLimit,
    description,
    inputSpec,
    outputSpec,
    constraints,
    samples,
    languageCodes,
    activeLanguage,
    filledLanguages,
    hasValidSample,
    saving,
    publishing,
    loading,
    preview,
    hasChanges,
    languageOptions,
    setTitle,
    setDifficulty,
    setTagInput,
    setTimeLimit,
    setDescription,
    setInputSpec,
    setOutputSpec,
    setConstraints,
    setActiveLanguage,
    setLanguageCode,
    addTag,
    removeTag,
    addSample,
    removeSample,
    updateSample,
    saveDraft,
    publish,
  } = useProblemEditor({
    workspaceId: workspace.workspaceId,
    problemId,
    onError: (msg) => push(msg, 'error'),
  })

  const setBreadcrumbOverride = breadcrumb?.setBreadcrumbOverride

  useEffect(() => {
    if (!setBreadcrumbOverride) return
    const label = title.trim() || (isNew ? 'New problem' : 'Problem')
    setBreadcrumbOverride([
      { label: 'Problems', to: listPath },
      { label, to: getEditorPath(problemId) },
    ])
    return () => setBreadcrumbOverride(null)
  }, [setBreadcrumbOverride, title, isNew, listPath, problemId, getEditorPath])

  const handleSaveDraft = async (asNewVersion: boolean) => {
    const res = await saveDraft(asNewVersion)
    if (!res) return
    push('Draft saved', 'success')
    if (res.id && res.id !== problemId) {
      navigate(getEditorPath(res.id))
    }
  }

  const handlePublish = async (asNewVersion: boolean) => {
    const res = await publish(asNewVersion)
    if (!res) return
    push('Problem published', 'success')
    navigate(listPath)
  }

  const isPreviewMode = searchParams.get('view') === 'preview'
  const openPreview = () => {
    const next = new URLSearchParams(searchParams)
    next.set('view', 'preview')
    setSearchParams(next)
  }
  const closePreview = () => {
    const next = new URLSearchParams(searchParams)
    next.delete('view')
    setSearchParams(next)
  }

  const showPublish = status === 'draft' || hasChanges
  const showSave = hasChanges

  const actionsDisabled = saving || publishing
  const publishDisabled = actionsDisabled || !hasValidSample
  const publishLabel = publishing ? 'Publishing…' : 'Publish'
  const saveLabel = saving ? 'Saving…' : 'Save draft'
  const publishTooltip = !hasValidSample ? 'Add at least one input/output sample before publishing.' : ''

  return (
    <div className="panel">
      <div className="panel-header problem-editor-header">
        <div className="panel-title">
          <div className="eyebrow">Problems</div>
          <h2 className="problem-editor-title" style={{ margin: '6px 0' }}>
            {isNew ? 'Create problem' : 'Edit problem'}
          </h2>
          <div className="preview-meta">
            <span className="chip subtle">{status === 'published' ? 'Published' : 'Draft'}</span>
            <span className="chip subtle">v{version}</span>
          </div>
        </div>
        <div className="editor-actions">
          <div className="editor-actions-row editor-actions-preview">
            {!isPreviewMode ? (
              <IconButton
                onClick={openPreview}
                label="Preview"
                icon={<Icon name="preview" />}
                className="mobile-only"
                variant="ghost"
              />
            ) : (
              <IconButton
                onClick={closePreview}
                label="Back to editor"
                icon={<Icon name="edit" />}
                className="mobile-only"
                variant="ghost"
              />
            )}
          </div>
          <div className="editor-actions-row">
            <Link className="button ghost small" to={listPath}>
              Back to list
            </Link>
            {showPublish ? (
              <span title={publishTooltip}>
                <Button
                  className="small"
                  variant="success"
                  onClick={() => {
                    if (isNew) {
                      handlePublish(false)
                    } else {
                      setConfirmAction('publish')
                    }
                  }}
                  disabled={publishDisabled}
                >
                  {publishLabel}
                </Button>
              </span>
            ) : null}
            {showSave ? (
              <Button
                className="small"
                variant="primary"
                onClick={() => {
                  if (isNew) {
                    handleSaveDraft(false)
                  } else {
                    setConfirmAction('draft')
                  }
                }}
                disabled={actionsDisabled}
              >
                {saveLabel}
              </Button>
            ) : null}
          </div>
        </div>
      </div>

      <Split
        className={`problem-editor split ${isPreviewMode ? 'preview-mode' : ''}`}
        direction="horizontal"
        sizes={[60, 40]}
        minSize={[360, 320]}
        gutterSize={12}
        snapOffset={0}
        cursor="col-resize"
        elementStyle={(_, size, gutterSize) => ({
          flexBasis: `calc(${size}% - ${gutterSize}px)`,
        })}
        gutterStyle={(_, gutterSize) => ({
          flexBasis: `${gutterSize}px`,
        })}
      >
        <div className="problem-form">
          {loading ? <LoadingState message="Loading..." variant="inline" /> : null}
          <label className="field">
            <span>Title</span>
            <input className="input" value={title} onChange={(e) => setTitle(e.target.value)} placeholder="Two Sum" />
          </label>

          <div className="field-row">
            <label className="field">
              <span>Difficulty</span>
              <Dropdown
                value={difficulty}
                onChange={(val) => setDifficulty(val as any)}
                options={[
                  { label: 'Easy', value: 'easy' },
                  { label: 'Medium', value: 'medium' },
                  { label: 'Hard', value: 'hard' },
                ]}
              />
            </label>
            <label className="field">
              <span>Time limit (minutes)</span>
              <input
                className="input"
                type="number"
                min={5}
                max={240}
                value={timeLimit}
                onChange={(e) => setTimeLimit(parseInt(e.target.value || '0', 10))}
              />
            </label>
          </div>

          <label className="field">
            <span>Tags</span>
            <TagInput value={tagInput} onChange={setTagInput} tags={tags} onAdd={addTag} onRemove={removeTag} />
            {tags.length === 0 ? <span className="helper">No tags yet.</span> : null}
          </label>

          <label className="field">
            <span>Description (Markdown)</span>
            <div className="md-editor">
              <MDEditor
                value={description}
                onChange={(val) => setDescription(val || '')}
                preview="edit"
                height={220}
                textareaProps={{
                  placeholder: 'Problem statement, background, what to implement...',
                }}
              />
            </div>
          </label>

          <div className="field-row">
            <label className="field">
              <span>Input specification</span>
              <textarea
                className="input"
                rows={4}
                value={inputSpec}
                onChange={(e) => setInputSpec(e.target.value)}
                placeholder="Describe input format and parameters."
              />
            </label>
            <label className="field">
              <span>Output specification</span>
              <textarea
                className="input"
                rows={4}
                value={outputSpec}
                onChange={(e) => setOutputSpec(e.target.value)}
                placeholder="Describe expected output."
              />
            </label>
          </div>

          <label className="field">
            <span>Constraints</span>
            <textarea
              className="input"
              rows={3}
              value={constraints}
              onChange={(e) => setConstraints(e.target.value)}
              placeholder="e.g., 1 ≤ n ≤ 10^5"
            />
          </label>

          <ProblemLanguagesSection
            isReadOnly={actionsDisabled}
            languageOptions={languageOptions}
            activeLanguage={activeLanguage}
            code={languageCodes[activeLanguage] || ''}
            filledLanguages={filledLanguages}
            onLanguageChange={setActiveLanguage}
            onCodeChange={(value) => setLanguageCode(activeLanguage, value)}
            onRemoveLanguage={(language) => setLanguageCode(language, '')}
          />

          <SamplesEditor samples={samples} onAdd={addSample} onRemove={removeSample} onChange={updateSample} />
        </div>

        <ProblemPreview
          title={preview.title}
          difficulty={preview.difficulty}
          timeLimit={preview.timeLimit}
          tags={preview.tags}
          description={preview.description}
          inputSpec={preview.input}
          outputSpec={preview.output}
          constraints={preview.constraints}
          samples={preview.samples}
        />
      </Split>
      <ConfirmDialog
        open={confirmAction === 'publish'}
        title="Publish as a new version?"
        description="You can create a new published version or update the current one."
        primaryLabel="New version"
        secondaryLabel="Update current"
        primaryVariant="success"
        onPrimary={async () => {
          setConfirmAction(null)
          await handlePublish(true)
        }}
        onSecondary={async () => {
          setConfirmAction(null)
          await handlePublish(false)
        }}
        onClose={() => setConfirmAction(null)}
        primaryDisabled={publishing || saving || !hasValidSample}
        secondaryDisabled={publishing || saving || !hasValidSample}
      />
      <ConfirmDialog
        open={confirmAction === 'draft'}
        title="Save as a new version?"
        description="You can save a new draft version or update the current draft."
        primaryLabel="New version"
        secondaryLabel="Update current"
        onPrimary={async () => {
          setConfirmAction(null)
          await handleSaveDraft(true)
        }}
        onSecondary={async () => {
          setConfirmAction(null)
          await handleSaveDraft(false)
        }}
        onClose={() => setConfirmAction(null)}
        primaryDisabled={saving || publishing}
        secondaryDisabled={saving || publishing}
      />
    </div>
  )
}

export default ProblemEditorPage
