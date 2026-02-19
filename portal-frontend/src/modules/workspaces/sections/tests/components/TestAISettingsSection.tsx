import Icon from '@ui/components/Icon'
import Input from '@ui/components/Input'
import Checkbox from '@ui/components/Checkbox'
import Dropdown from '@ui/components/Dropdown'
import IconButton from '@ui/components/IconButton'
import type { ScoringCriterionOption, SelectOption } from '../constants'

type Props = {
  aiVoice: string
  scoringAgenda: string
  aiInstruction: string
  scoringCriteria: string[]
  criteriaSearch: string
  criteriaExpanded: boolean
  scoringAgendaDescription: string
  maxCriteriaPerTest: number
  allowInterviewerResults: boolean
  isReadOnly: boolean
  voicePreviewLoading: boolean
  aiVoiceOptions: SelectOption[]
  scoringAgendaOptions: SelectOption[]
  criteriaOptions: ScoringCriterionOption[]
  filteredCriteria: ScoringCriterionOption[]
  onAiVoiceChange: (value: string) => void
  onScoringAgendaChange: (value: string) => void
  onInstructionChange: (value: string) => void
  onCriteriaSearchChange: (value: string) => void
  onToggleCriteriaExpanded: () => void
  onToggleCriterion: (value: string) => void
  onAllowInterviewerResultsChange: (value: boolean) => void
  onPlayVoice: () => void
}

const TestAISettingsSection = ({
  aiVoice,
  scoringAgenda,
  aiInstruction,
  scoringCriteria,
  criteriaSearch,
  criteriaExpanded,
  scoringAgendaDescription,
  maxCriteriaPerTest,
  allowInterviewerResults,
  isReadOnly,
  voicePreviewLoading,
  aiVoiceOptions,
  scoringAgendaOptions,
  criteriaOptions,
  filteredCriteria,
  onAiVoiceChange,
  onScoringAgendaChange,
  onInstructionChange,
  onCriteriaSearchChange,
  onToggleCriteriaExpanded,
  onToggleCriterion,
  onAllowInterviewerResultsChange,
  onPlayVoice,
}: Props) => {
  return (
    <section className="test-section">
      <div className="test-section-header">
        <div>
          <h3>AI settings</h3>
          <p className="helper">Tune the interviewer, scoring agenda, and criteria.</p>
        </div>
      </div>
      <div className="field-row">
        <label className="field">
          <span>AI voice</span>
          <div className="ai-voice-row">
            <Dropdown value={aiVoice} options={aiVoiceOptions} onChange={onAiVoiceChange} disabled={isReadOnly} />
            <IconButton
              icon={<Icon name="speaker" />}
              label={voicePreviewLoading ? 'Loading voice sample' : 'Play voice sample'}
              variant="ghost"
              className="ai-voice-play"
              onClick={onPlayVoice}
              disabled={isReadOnly || voicePreviewLoading || !aiVoice}
            />
          </div>
        </label>
        <label className="field">
          <span>Scoring agenda</span>
          <Dropdown
            value={scoringAgenda}
            options={scoringAgendaOptions}
            onChange={onScoringAgendaChange}
            disabled={isReadOnly}
          />
          {scoringAgendaDescription ? <div className="helper">{scoringAgendaDescription}</div> : null}
        </label>
      </div>
      <label className="field">
        <span>Custom instruction</span>
        <textarea
          className="input test-ai-instructions"
          rows={4}
          value={aiInstruction}
          onChange={(event) => onInstructionChange(event.target.value)}
          placeholder="Explain what this agenda is for and what the interviewer should emphasize."
          disabled={isReadOnly}
        />
        <div className="helper">Describe the scoring agenda and any special focus areas for the interviewer agent to follow.</div>
      </label>
      <div className="field">
        <span>Scoring criteria</span>
        <div className="criteria-toolbar">
          <div className="criteria-selected-count">
            {maxCriteriaPerTest > 0
              ? `${scoringCriteria.length}/${maxCriteriaPerTest} selected`
              : `${scoringCriteria.length} selected`}
          </div>
        </div>
        <div className="criteria-selected">
          {scoringCriteria.length ? (
            scoringCriteria.map((criterion) => {
              const meta = criteriaOptions.find((item) => item.value === criterion)
              return (
                <span key={criterion} className="chip subtle">
                  {meta?.label || criterion}
                </span>
              )
            })
          ) : (
            <span className="helper">No criteria selected.</span>
          )}
          <IconButton
            icon={<Icon name={criteriaExpanded ? 'chevron-up' : 'chevron-down'} />}
            label={criteriaExpanded ? 'Collapse criteria' : 'Expand criteria'}
            variant="ghost"
            className="criteria-toggle icon-button-plain"
            onClick={onToggleCriteriaExpanded}
          />
        </div>
        {criteriaExpanded ? (
          <>
            <div className="criteria-search">
              <Input
                value={criteriaSearch}
                onChange={(event) => onCriteriaSearchChange(event.target.value)}
                placeholder="Search criteria"
                disabled={isReadOnly}
              />
            </div>
            <div className="criteria-grid">
              {filteredCriteria.length === 0 ? (
                <div className="helper criteria-empty">No criteria match this search.</div>
              ) : (
                filteredCriteria.map((criterion) => (
                  <div key={criterion.value} className="criteria-row">
                    <Checkbox
                      label={criterion.label}
                      checked={scoringCriteria.includes(criterion.value)}
                      onChange={() => onToggleCriterion(criterion.value)}
                      disabled={isReadOnly || (!!maxCriteriaPerTest && !scoringCriteria.includes(criterion.value) && scoringCriteria.length >= maxCriteriaPerTest)}
                    />
                    <div className="helper">{criterion.description}</div>
                  </div>
                ))
              )}
            </div>
          </>
        ) : null}
      </div>
      <div className="field">
        <span>Candidate access</span>
        <Checkbox
          label="Allow candidate to view results"
          checked={allowInterviewerResults}
          onChange={(event) => onAllowInterviewerResultsChange(event.target.checked)}
          disabled={isReadOnly}
        />
        <div className="helper">When disabled, only admins can view detailed results.</div>
      </div>
    </section>
  )
}

export default TestAISettingsSection
