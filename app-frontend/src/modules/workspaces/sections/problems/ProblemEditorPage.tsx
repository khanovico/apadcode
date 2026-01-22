import { useEffect, useMemo, useState } from 'react'
import { Link, useOutletContext, useParams } from 'react-router-dom'
import { WorkspaceMembership, Problem, workspaceApi } from '../../api'
import Button from '@ui/components/Button'
import { useToast } from '@ui/components/ToastContext'
import { WORKSPACE_ROUTES } from '@consts/routePaths'
import Dropdown from '@ui/components/Dropdown'
import Split from 'react-split'
import MDEditor from '@uiw/react-md-editor'
import Input from '@ui/components/Input'

type OutletCtx = { workspace: WorkspaceMembership }

const ProblemEditorPage = () => {
  const { workspace } = useOutletContext<OutletCtx>()
  const { problemId } = useParams()
  const isNew = !problemId
  const { push } = useToast()

  const [title, setTitle] = useState('')
  const [difficulty, setDifficulty] = useState<'easy' | 'medium' | 'hard'>('medium')
  const [tags, setTags] = useState<string[]>([])
  const [tagInput, setTagInput] = useState('')
  const [timeLimit, setTimeLimit] = useState(60)
  const [description, setDescription] = useState('')
  const [inputSpec, setInputSpec] = useState('')
  const [outputSpec, setOutputSpec] = useState('')
  const [constraints, setConstraints] = useState('')
  const [samples, setSamples] = useState<{ in: string; out: string }[]>([{ in: '', out: '' }])
  const [saving, setSaving] = useState(false)
  const [loading, setLoading] = useState(!isNew)

  const preview = useMemo(() => {
    return {
      title: title || 'Untitled problem',
      difficulty,
      description,
      input: inputSpec,
      output: outputSpec,
      constraints,
      samples,
      tags,
      timeLimit,
    }
  }, [title, difficulty, description, inputSpec, outputSpec, constraints, samples, tags, timeLimit])

  const addTag = () => {
    const value = tagInput.trim()
    if (!value || tags.includes(value)) return
    setTags((t) => [...t, value])
    setTagInput('')
  }

  const removeTag = (tag: string) => setTags((t) => t.filter((x) => x !== tag))

  const updateSample = (idx: number, key: 'in' | 'out', value: string) => {
    setSamples((prev) => prev.map((s, i) => (i === idx ? { ...s, [key]: value } : s)))
  }

  const addSample = () => setSamples((prev) => [...prev, { in: '', out: '' }])
  const removeSample = (idx: number) => setSamples((prev) => prev.filter((_, i) => i !== idx))

  const handleSave = () => {
    setSaving(true)
    workspaceApi
      .saveProblem(workspace.workspaceId, {
        id: problemId,
        title,
        difficulty,
        tags,
        timeLimitMinutes: timeLimit,
        description,
        inputSpec,
        outputSpec,
        constraints,
        samples: samples.map((s) => ({ input: s.in, output: s.out })),
      })
      .then((res: any) => {
        push('Problem saved', 'success')
        if (isNew && res?.id) {
          // could navigate to edit page; keep inline for now
        }
      })
      .catch((err: unknown) => {
        const msg = err instanceof Error ? err.message : 'Failed to save problem'
        push(msg, 'error')
      })
      .finally(() => setSaving(false))
  }

  const markdownSource = (value: string) => {
    const trimmed = value?.trim()
    return trimmed?.length ? trimmed : ''
  }

  useEffect(() => {
    if (!problemId) return
    setLoading(true)
    workspaceApi
      .getProblem(workspace.workspaceId, problemId)
      .then((p: Problem) => {
        setTitle(p.title)
        setDifficulty(p.difficulty as any)
        setTags(p.tags || [])
        setTimeLimit(p.timeLimitMinutes || 60)
        setDescription(p.description || '')
        setInputSpec(p.inputSpec || '')
        setOutputSpec(p.outputSpec || '')
        setConstraints(p.constraints || '')
        setSamples((p.samples || []).map((s) => ({ in: s.input, out: s.output })) || [{ in: '', out: '' }])
      })
      .catch((err: unknown) => {
        const msg = err instanceof Error ? err.message : 'Failed to load problem'
        push(msg, 'error')
      })
      .finally(() => setLoading(false))
  }, [problemId, workspace.workspaceId])

  return (
    <div className="panel">
      <div className="panel-header">
        <div>
          <div className="eyebrow">Problems</div>
          <h2 style={{ margin: '6px 0' }}>{isNew ? 'Create problem' : 'Edit problem'}</h2>
          <p className="helper">{isNew ? 'Draft a new coding challenge.' : `Editing problem ${problemId || ''}.`}</p>
        </div>
        <div className="actions">
          <Link className="button ghost" to={WORKSPACE_ROUTES.problemsList(workspace.workspaceSlug)}>
            ← Back to list
          </Link>
          <Button variant="primary" onClick={handleSave} disabled={saving}>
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
            <div className="tag-input">
              <Input
                value={tagInput}
                onChange={(e) => setTagInput(e.target.value)}
                onKeyDown={(e) => {
                  if (e.key === 'Enter') {
                    e.preventDefault()
                    addTag()
                  }
                }}
                placeholder="arrays, dp, recursion"
                action={{
                  label: '+',
                  onClick: addTag,
                  disabled: !tagInput.trim(),
                  ariaLabel: 'Add tag',
                }}
              />
              <div className="tag-inline-list" aria-live="polite">
                {tags.map((tag) => (
                  <span key={tag} className="chip">
                    {tag}
                    <button className="tag-remove" type="button" onClick={() => removeTag(tag)}>
                      ×
                    </button>
                  </span>
                ))}
              </div>
            </div>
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

          <div className="field">
            <div className="panel-header" style={{ padding: 0 }}>
              <span>Samples</span>
              <Button variant="ghost" className="small add-action" onClick={addSample}>
                Add sample
              </Button>
            </div>
            <div className="samples">
              {samples.map((s, idx) => (
                <div key={idx} className="sample-row">
                  <div className="sample-row-header">
                    <strong>Sample #{idx + 1}</strong>
                    <button
                      type="button"
                      className="sample-remove"
                      onClick={() => removeSample(idx)}
                      disabled={samples.length === 1}
                      aria-label="Remove sample"
                    >
                      –
                    </button>
                  </div>
                  <div className="sample-row-body">
                    <label className="field">
                      <span>Input</span>
                      <textarea
                        className="input"
                        rows={2}
                        value={s.in}
                        onChange={(e) => updateSample(idx, 'in', e.target.value)}
                      />
                    </label>
                    <label className="field">
                      <span>Output</span>
                      <textarea
                        className="input"
                        rows={2}
                        value={s.out}
                        onChange={(e) => updateSample(idx, 'out', e.target.value)}
                      />
                    </label>
                  </div>
                </div>
              ))}
            </div>
          </div>
        </div>

        <div className="problem-preview">
          <div className="eyebrow">Preview</div>
            <h3 style={{ margin: '6px 0' }}>{preview.title}</h3>
            <div className="preview-meta">
              <span className="chip">{preview.difficulty}</span>
              <span className="chip subtle">{preview.timeLimit} min</span>
              {preview.tags.map((tag) => (
                <span key={tag} className="chip subtle">
                  {tag}
                </span>
              ))}
            </div>
            <section className="preview-section">
              <h4>Description</h4>
              <MDEditor.Markdown
                className="markdown-preview"
                source={markdownSource(preview.description)}
              />
            </section>
            {preview.input?.trim() ? (
              <section className="preview-section">
                <h4>Input</h4>
                <MDEditor.Markdown className="markdown-preview" source={markdownSource(preview.input)} />
              </section>
            ) : null}
            {preview.output?.trim() ? (
              <section className="preview-section">
                <h4>Output</h4>
                <MDEditor.Markdown className="markdown-preview" source={markdownSource(preview.output)} />
              </section>
            ) : null}
            {preview.constraints?.trim() ? (
              <section className="preview-section">
                <h4>Constraints</h4>
                <MDEditor.Markdown className="markdown-preview" source={markdownSource(preview.constraints)} />
              </section>
            ) : null}
            <section className="preview-section">
              <h4>Samples</h4>
              {preview.samples.map((s, idx) => (
                <div key={idx} className="sample-preview">
                  <strong>Input</strong>
                  <pre>{s.in || '—'}</pre>
                  <strong>Output</strong>
                  <pre>{s.out || '—'}</pre>
                </div>
              ))}
            </section>
          </div>
      </Split>
    </div>
  )
}

export default ProblemEditorPage
