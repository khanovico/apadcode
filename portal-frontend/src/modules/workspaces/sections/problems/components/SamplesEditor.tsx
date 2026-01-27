type Sample = { in: string; out: string }

type Props = {
  samples: Sample[]
  onAdd: () => void
  onRemove: (index: number) => void
  onChange: (index: number, key: 'in' | 'out', value: string) => void
}

const SamplesEditor = ({ samples, onAdd, onRemove, onChange }: Props) => {
  return (
    <div className="field">
      <div className="panel-header sample-header" style={{ padding: 0 }}>
        <span>Samples</span>
        <button className="button ghost small add-action" type="button" onClick={onAdd}>
          Add sample
        </button>
      </div>
      <div className="samples">
        {samples.map((sample, idx) => (
          <div key={idx} className="sample-row">
            <div className="sample-row-header">
              <strong>Sample #{idx + 1}</strong>
              <button
                type="button"
                className="sample-remove"
                onClick={() => onRemove(idx)}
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
                  value={sample.in}
                  onChange={(e) => onChange(idx, 'in', e.target.value)}
                />
              </label>
              <label className="field">
                <span>Output</span>
                <textarea
                  className="input"
                  rows={2}
                  value={sample.out}
                  onChange={(e) => onChange(idx, 'out', e.target.value)}
                />
              </label>
            </div>
          </div>
        ))}
      </div>
    </div>
  )
}

export default SamplesEditor
