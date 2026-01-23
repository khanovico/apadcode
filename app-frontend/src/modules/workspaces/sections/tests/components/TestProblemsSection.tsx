import Icon from '@ui/components/Icon'
import Button from '@ui/components/Button'
import Dropdown from '@ui/components/Dropdown'
import IconButton from '@ui/components/IconButton'
import type { ProblemOption, ProblemSettings } from '../constants'

type Props = {
  selectedProblems: ProblemOption[]
  availableProblems: ProblemOption[]
  problemPicker: string
  problemSettings: ProblemSettings
  languageEditors: Record<string, boolean>
  languageOptions: string[]
  isReadOnly: boolean
  onProblemPickerChange: (value: string) => void
  onAddProblem: () => void
  onMoveProblem: (index: number, direction: number) => void
  onRemoveProblem: (id: string) => void
  onToggleLanguageEditor: (id: string) => void
  onToggleProblemLanguage: (id: string, lang: string) => void
}

const TestProblemsSection = ({
  selectedProblems,
  availableProblems,
  problemPicker,
  problemSettings,
  languageEditors,
  languageOptions,
  isReadOnly,
  onProblemPickerChange,
  onAddProblem,
  onMoveProblem,
  onRemoveProblem,
  onToggleLanguageEditor,
  onToggleProblemLanguage,
}: Props) => {
  return (
    <section className="test-section">
      <div className="test-section-header">
        <div>
          <h3>Problems</h3>
          <p className="helper">Pick problems and order them for the session.</p>
        </div>
      </div>
      <div className="test-problem-picker">
        <Dropdown
          value={problemPicker}
          options={availableProblems.map((problem) => ({
            label: `${problem.title} (${problem.difficulty})`,
            value: problem.id,
          }))}
          onChange={onProblemPickerChange}
          placeholder={availableProblems.length ? 'Select a problem' : 'No more problems'}
          disabled={isReadOnly || availableProblems.length === 0}
        />
        <Button variant="primary" className="small" onClick={onAddProblem} disabled={!problemPicker || isReadOnly}>
          Add problem
        </Button>
      </div>
      <div className="test-problem-list">
        {selectedProblems.length === 0 ? (
          <div className="helper">No problems selected yet.</div>
        ) : (
          selectedProblems.map((problem, index) => (
            <div key={problem.id} className="test-problem-row">
              <div className="test-problem-body">
                <div className="test-problem-title">
                  {index + 1}. {problem.title}
                </div>
                <div className="helper">
                  {problem.difficulty} - {problem.timeLimitMinutes} min
                </div>
                <div className="problem-language-header">
                  <span className="helper">Allowed languages</span>
                  <IconButton
                    icon={<Icon name="edit" />}
                    label="Edit languages"
                    variant="ghost"
                    className="problem-language-edit icon-button-plain"
                    onClick={() => onToggleLanguageEditor(problem.id)}
                    disabled={isReadOnly}
                  />
                </div>
                <div className="problem-language-list">
                  {(problemSettings[problem.id]?.languages || []).length ? (
                    (problemSettings[problem.id]?.languages || []).map((lang) => (
                      <span key={lang} className="chip subtle">
                        {lang}
                      </span>
                    ))
                  ) : (
                    <span className="helper">No languages selected.</span>
                  )}
                </div>
                {languageEditors[problem.id] ? (
                  <div className="problem-language-options">
                    {languageOptions.map((lang) => {
                      const active = (problemSettings[problem.id]?.languages || []).includes(lang)
                      return (
                        <button
                          key={lang}
                          type="button"
                          className={`chip toggle ${active ? 'active' : ''}`}
                          onClick={() => onToggleProblemLanguage(problem.id, lang)}
                          aria-pressed={active}
                          disabled={isReadOnly}
                        >
                          {lang}
                        </button>
                      )
                    })}
                  </div>
                ) : null}
              </div>
              <div className="test-problem-actions">
                <IconButton
                  icon={<Icon name="chevron-up" />}
                  label="Move up"
                  variant="ghost"
                  className="icon-button-plain"
                  onClick={() => onMoveProblem(index, -1)}
                  disabled={isReadOnly || index === 0}
                />
                <IconButton
                  icon={<Icon name="chevron-down" />}
                  label="Move down"
                  variant="ghost"
                  className="icon-button-plain"
                  onClick={() => onMoveProblem(index, 1)}
                  disabled={isReadOnly || index === selectedProblems.length - 1}
                />
                <IconButton
                  icon={<Icon name="trash" />}
                  label="Remove problem"
                  variant="ghost"
                  className="icon-button-plain"
                  onClick={() => onRemoveProblem(problem.id)}
                  disabled={isReadOnly}
                />
              </div>
            </div>
          ))
        )}
      </div>
    </section>
  )
}

export default TestProblemsSection
