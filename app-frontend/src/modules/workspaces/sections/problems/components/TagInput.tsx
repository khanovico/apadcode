import Input from '@ui/components/Input'

type Props = {
  value: string
  onChange: (value: string) => void
  tags: string[]
  onAdd: () => void
  onRemove: (tag: string) => void
}

const TagInput = ({ value, onChange, tags, onAdd, onRemove }: Props) => {
  return (
    <div className="tag-input">
      <Input
        value={value}
        onChange={(e) => onChange(e.target.value)}
        onKeyDown={(e) => {
          if (e.key === 'Enter') {
            e.preventDefault()
            onAdd()
          }
        }}
        placeholder="arrays, dp, recursion"
        action={{
          label: '+',
          onClick: onAdd,
          disabled: !value.trim(),
          ariaLabel: 'Add tag',
        }}
      />
      <div className="tag-inline-list" aria-live="polite">
        {tags.map((tag) => (
          <span key={tag} className="chip">
            {tag}
            <button className="tag-remove" type="button" onClick={() => onRemove(tag)}>
              ×
            </button>
          </span>
        ))}
      </div>
    </div>
  )
}

export default TagInput
