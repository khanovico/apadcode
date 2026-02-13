import MarkdownBlock from './MarkdownBlock'

type PreviewSample = { in: string; out: string }

type Props = {
  title: string
  difficulty: string
  timeLimit: number
  tags: string[]
  description: string
  inputSpec: string
  outputSpec: string
  constraints: string
  samples: PreviewSample[]
}

const ProblemPreview = ({
  title,
  difficulty,
  timeLimit,
  tags,
  description,
  inputSpec,
  outputSpec,
  constraints,
  samples,
}: Props) => {
  return (
    <div className="problem-preview">
      <div className="eyebrow">Preview</div>
      <h3 style={{ margin: '6px 0' }}>{title}</h3>
      <div className="preview-meta">
        <span className="chip">{difficulty}</span>
        <span className="chip subtle">{timeLimit} min</span>
        {tags.map((tag) => (
          <span key={tag} className="chip subtle">
            {tag}
          </span>
        ))}
      </div>
      <section className="preview-section">
        <h4>Description</h4>
        <MarkdownBlock content={description} />
      </section>
      {inputSpec?.trim() ? (
        <section className="preview-section">
          <h4>Input</h4>
          <MarkdownBlock content={inputSpec} />
        </section>
      ) : null}
      {outputSpec?.trim() ? (
        <section className="preview-section">
          <h4>Output</h4>
          <MarkdownBlock content={outputSpec} />
        </section>
      ) : null}
      {constraints?.trim() ? (
        <section className="preview-section">
          <h4>Constraints</h4>
          <MarkdownBlock content={constraints} />
        </section>
      ) : null}
      <section className="preview-section">
        <h4>Samples</h4>
        <div className="sample-preview-list">
          {samples.map((sample, idx) => (
            <div key={idx} className="sample-preview">
              <div className="sample-preview-row">
                <span className="sample-preview-label">Input</span>
                <pre>{sample.in || '—'}</pre>
              </div>
              <div className="sample-preview-row">
                <span className="sample-preview-label">Output</span>
                <pre>{sample.out || '—'}</pre>
              </div>
            </div>
          ))}
        </div>
      </section>
    </div>
  )
}

export default ProblemPreview
