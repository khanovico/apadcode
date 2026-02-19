type Props = {
  track: string
  status: 'draft' | 'public'
  problemsCount: number
  totalProblemMinutes: number
  selectedLanguagesCount: number
  durationMinutes: number
  aiVoiceLabel: string
  scoringAgendaLabel: string
  scoringCriteriaCount: number
  maxCriteriaPerTest: number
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
  maxCriteriaPerTest,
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
            <strong>{status === 'public' ? 'Public' : 'Draft'}</strong>
          </li>
          <li>
            <span className="helper">Problems count</span>
            <strong>{problemsCount}</strong>
          </li>
          <li>
            <span className="helper">Test time</span>
            <strong>{totalProblemMinutes} min</strong>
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
            <span className="helper">Criteria count</span>
            <strong>
              {maxCriteriaPerTest > 0 ? `${scoringCriteriaCount}/${maxCriteriaPerTest}` : scoringCriteriaCount}
            </strong>
          </li>
          <li>
            <span className="helper">Interviewer results</span>
            <strong>{allowInterviewerResults ? 'Allowed' : 'Hidden'}</strong>
          </li>
        </ul>
      </div>
    </aside>
  )
}

export default TestSummary
