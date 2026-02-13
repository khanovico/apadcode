import Dropdown from '@ui/components/Dropdown'
import type { ProblemLanguageOption } from '../constants'

type Props = {
  isReadOnly: boolean
  languageOptions: ProblemLanguageOption[]
  activeLanguage: string
  code: string
  filledLanguages: string[]
  onLanguageChange: (value: string) => void
  onCodeChange: (value: string) => void
  onRemoveLanguage: (value: string) => void
}

const ProblemLanguagesSection = ({
  isReadOnly,
  languageOptions,
  activeLanguage,
  code,
  filledLanguages,
  onLanguageChange,
  onCodeChange,
  onRemoveLanguage,
}: Props) => {
  const filledLanguageSet = new Set(filledLanguages)
  /////////////////////////////////////////////////////////////////////
  ////// TODO:
  ////// This should not be used (as a hard limit) for the executable lanaguage choices
  ////// Language list should be strictly provided by the problem itself.
  /////////////////////////////////////////////////////////////////////
  const enabledLanguageSet = new Set(['python', 'javascript'])
  const inactiveLanguageReason = 'Coming soon...'
  const labelByValue = new Map(languageOptions.map((option) => [option.value, option.label]))
  const dropdownOptions = languageOptions.map((option) => ({
    label: option.label,
    metaLabel: filledLanguageSet.has(option.value) ? 'Added' : undefined,
    metaClassName: 'chip subtle',
    active: enabledLanguageSet.has(option.value),
    inactive_reason: enabledLanguageSet.has(option.value) ? undefined : inactiveLanguageReason,
    value: option.value,
  }))

  return (
    <section className="problem-language-section">
      <div className="problem-language-header">
        <div>
          <h3>Starter code</h3>
          <p className="helper">Choose a language and add starter code. Only filled entries are saved.</p>
        </div>
      </div>
      <div className="problem-language-controls">
        <div className="field">
          <span>Language</span>
          <Dropdown
            value={activeLanguage}
            options={dropdownOptions}
            onChange={onLanguageChange}
            disabled={isReadOnly}
            closeOnSelect
          />
        </div>
      </div>
      <label className="field">
        <span>Code</span>
        <textarea
          className="input problem-language-code"
          rows={6}
          value={code}
          onChange={(event) => onCodeChange(event.target.value)}
          placeholder="Starter code for the selected language."
          disabled={isReadOnly}
        />
      </label>
      <div className="problem-language-list">
        {filledLanguages.length > 0 ? (
          filledLanguages.map((lang) => (
            <span key={lang} className="chip subtle">
              {labelByValue.get(lang) || lang}
              <button
                className="tag-remove"
                type="button"
                onClick={() => onRemoveLanguage(lang)}
                disabled={isReadOnly}
                aria-label={`Remove ${labelByValue.get(lang) || lang} starter code`}
              >
                ×
              </button>
            </span>
          ))
        ) : (
          <span className="helper">No starter code added yet.</span>
        )}
      </div>
    </section>
  )
}

export default ProblemLanguagesSection
