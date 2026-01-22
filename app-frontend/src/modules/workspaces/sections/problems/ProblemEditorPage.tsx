import { Link, useNavigate, useOutletContext, useParams } from 'react-router-dom'
import { WorkspaceMembership } from '../../api'
import Button from '@ui/components/Button'
import { useToast } from '@ui/components/ToastContext'
import { WORKSPACE_ROUTES } from '@consts/routePaths'
import Dropdown from '@ui/components/Dropdown'
import Split from 'react-split'
import MDEditor from '@uiw/react-md-editor'
import TagInput from './components/TagInput'
import SamplesEditor from './components/SamplesEditor'
import ProblemPreview from './components/ProblemPreview'
import useProblemEditor from './hooks/useProblemEditor'

type OutletCtx = { workspace: WorkspaceMembership }

const ProblemEditorPage = () => {
  const { workspace } = useOutletContext<OutletCtx>()
  const { problemId } = useParams()
  const { push } = useToast()
  const navigate = useNavigate()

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
    saving,
    loading,
    preview,
    setTitle,
    setDifficulty,
    setTagInput,
    setTimeLimit,
    setDescription,
    setInputSpec,
    setOutputSpec,
    setConstraints,
    addTag,
    removeTag,
    addSample,
    removeSample,
    updateSample,
    save,
  } = useProblemEditor({
    workspaceId: workspace.workspaceId,
    problemId,
    onError: (msg) => push(msg, 'error'),
    onSaved: (savedId) => {
      push('Problem saved', 'success')
      if (savedId && savedId !== problemId) {
        navigate(WORKSPACE_ROUTES.problemsEditor(workspace.workspaceSlug, savedId))
      }
    },
  })

  return (
    <div className="panel">
      <div className="panel-header">
        <div>
          <div className="eyebrow">Problems</div>
          <h2 style={{ margin: '6px 0' }}>{isNew ? 'Create problem' : 'Edit problem'}</h2>
          <p className="helper">{isNew ? 'Draft a new coding challenge.' : `Editing problem ${problemId || ''}.`}</p>
          <div className="preview-meta">
            <span className="chip subtle">{status === 'published' ? 'Published' : 'Draft'}</span>
            <span className="chip subtle">v{version}</span>
          </div>
        </div>
        <div className="actions">
          <Link className="button ghost" to={WORKSPACE_ROUTES.problemsList(workspace.workspaceSlug)}>
            ← Back to list
          </Link>
          <Button variant="primary" onClick={save} disabled={saving}>
            {saving ? 'Saving…' : 'Save draft'}
          </Button>
        </div>
      </div>

      <Split
        className="problem-editor split"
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
          {loading ? <div className="helper">Loading...</div> : null}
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
    </div>
  )
}

export default ProblemEditorPage
