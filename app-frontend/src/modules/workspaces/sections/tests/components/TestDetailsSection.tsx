import Input from '@ui/components/Input'
import Dropdown from '@ui/components/Dropdown'
import TagInput from '@modules/workspaces/sections/problems/components/TagInput'
import type { SelectOption } from '../constants'

type Props = {
  loading: boolean
  status: 'draft' | 'active'
  name: string
  track: string
  description: string
  durationMinutes: number
  tags: string[]
  tagInput: string
  isReadOnly: boolean
  trackOptions: SelectOption[]
  onNameChange: (value: string) => void
  onTrackChange: (value: string) => void
  onDurationChange: (value: number) => void
  onDescriptionChange: (value: string) => void
  onTagInputChange: (value: string) => void
  onAddTag: () => void
  onRemoveTag: (tag: string) => void
}

const TestDetailsSection = ({
  loading,
  status,
  name,
  track,
  description,
  durationMinutes,
  tags,
  tagInput,
  isReadOnly,
  trackOptions,
  onNameChange,
  onTrackChange,
  onDurationChange,
  onDescriptionChange,
  onTagInputChange,
  onAddTag,
  onRemoveTag,
}: Props) => {
  return (
    <section className="test-section">
      <div className="test-section-header">
        <div>
          <h3>Details</h3>
          <p className="helper">Define the test and the role it targets.</p>
        </div>
        <span className="chip subtle">{status === 'active' ? 'Active' : 'Draft'}</span>
      </div>
      {loading ? <div className="helper">Loading test...</div> : null}
      <div className="field-row">
        <label className="field">
          <span>Test name</span>
          <Input
            value={name}
            onChange={(event) => onNameChange(event.target.value)}
            placeholder="Frontend foundations"
            disabled={isReadOnly}
          />
        </label>
        <label className="field">
          <span>Track</span>
          <Dropdown value={track} options={trackOptions} onChange={onTrackChange} disabled={isReadOnly} />
        </label>
      </div>
      <label className="field">
        <span>Session duration (minutes)</span>
        <Input
          type="number"
          min={15}
          max={240}
          value={durationMinutes}
          onChange={(event) => onDurationChange(parseInt(event.target.value || '0', 10))}
          disabled={isReadOnly}
        />
      </label>
      <label className="field">
        <span>Description</span>
        <textarea
          className="input test-description"
          rows={4}
          value={description}
          onChange={(event) => onDescriptionChange(event.target.value)}
          placeholder="Short instructions and expectations for interviewers."
          disabled={isReadOnly}
        />
      </label>
      <label className="field">
        <span>Tags</span>
        {isReadOnly ? (
          <div className="tag-list">
            {tags.length ? (
              tags.map((tag) => (
                <span key={tag} className="chip">
                  {tag}
                </span>
              ))
            ) : (
              <span className="helper">No tags yet.</span>
            )}
          </div>
        ) : (
          <>
            <TagInput
              value={tagInput}
              onChange={onTagInputChange}
              tags={tags}
              onAdd={onAddTag}
              onRemove={onRemoveTag}
            />
            {tags.length === 0 ? <span className="helper">No tags yet.</span> : null}
          </>
        )}
      </label>
    </section>
  )
}

export default TestDetailsSection
