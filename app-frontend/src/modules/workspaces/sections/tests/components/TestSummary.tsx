type Props = {
  track: string
  status: 'draft' | 'active'
  problemsCount: number
  totalProblemMinutes: number
  selectedLanguagesCount: number
  durationMinutes: number
  aiVoiceLabel: string
  scoringAgendaLabel: string
  scoringCriteriaCount: number
  allowInterviewerResults: boolean
  validationIssues: string[]
}

const TestSummary = ({
  track,
  status,
  problemsCount,
  totalProblemMinutes,
  selectedLanguagesCount,
  durationMinutes,
  aiVoiceLabel,
  scoringAgendaLabel,
  scoringCriteriaCount,
  allowInterviewerResults,
  validationIssues,
}: Props) => {
  return (
    <aside className="test-summary">
      <div className="subtle-card">
        <div className="eyebrow">Summary</div>
        <ul className="meta-list">
          <li>
            <span className="helper">Track</span>
            <strong>{track}</strong>
          </li>
          <li>
            <span className="helper">Status</span>
            <strong>{status === 'active' ? 'Active' : 'Draft'}</strong>
          </li>
          <li>
            <span className="helper">Problems</span>
            <strong>{problemsCount}</strong>
          </li>
          <li>
            <span className="helper">Problem time</span>
            <strong>{totalProblemMinutes} min</strong>
          </li>
          <li>
            <span className="helper">Languages</span>
            <strong>{selectedLanguagesCount}</strong>
          </li>
          <li>
            <span className="helper">Session limit</span>
            <strong>{durationMinutes} min</strong>
          </li>
          <li>
            <span className="helper">AI voice</span>
            <strong>{aiVoiceLabel}</strong>
          </li>
          <li>
            <span className="helper">Scoring agenda</span>
            <strong>{scoringAgendaLabel}</strong>
          </li>
          <li>
            <span className="helper">Criteria</span>
            <strong>{scoringCriteriaCount}</strong>
          </li>
          <li>
            <span className="helper">Interviewer results</span>
            <strong>{allowInterviewerResults ? 'Allowed' : 'Hidden'}</strong>
          </li>
        </ul>
      </div>
      {validationIssues.length ? (
        <div className="subtle-card">
          <div className="eyebrow">Needs attention</div>
          <ul className="meta-list">
            {validationIssues.map((issue) => (
              <li key={issue}>
                <span className="helper">{issue}</span>
              </li>
            ))}
          </ul>
        </div>
      ) : null}
    </aside>
  )
}

export default TestSummary
