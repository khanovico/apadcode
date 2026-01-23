import { useEffect } from 'react'
import { Link, useNavigate, useOutletContext, useParams } from 'react-router-dom'
import Button from '@ui/components/Button'
import { PERMISSIONS } from '@consts/permissions'
import { WORKSPACE_ROUTES } from '@consts/routePaths'
import { useToast } from '@ui/components/ToastContext'
import type { WorkspaceMembership } from '@modules/workspaces/api'
import { hasPermission as hasRolePermission } from '@modules/workspaces/permissions'
import { useWorkspaceBreadcrumb } from '@modules/workspaces/context/BreadcrumbContext'
import useTestEditor from './hooks/useTestEditor'
import TestSummary from './components/TestSummary'
import TestDetailsSection from './components/TestDetailsSection'
import TestAISettingsSection from './components/TestAISettingsSection'
import TestProblemsSection from './components/TestProblemsSection'

type OutletCtx = { workspace: WorkspaceMembership }

const TestEditorPage = () => {
  const { workspace } = useOutletContext<OutletCtx>()
  const { testId } = useParams()
  const navigate = useNavigate()
  const breadcrumb = useWorkspaceBreadcrumb()
  const { push } = useToast()
  const listPath = WORKSPACE_ROUTES.tests(workspace.workspaceSlug)
  const canEdit = hasRolePermission(workspace.role, PERMISSIONS.TEST_EDIT)

  const {
    isNew,
    isReadOnly,
    loading,
    error,
    status,
    name,
    track,
    description,
    durationMinutes,
    tags,
    tagInput,
    aiVoice,
    scoringAgenda,
    scoringCriteria,
    aiInstruction,
    allowInterviewerResults,
    criteriaSearch,
    criteriaExpanded,
    selectedProblems,
    availableProblems,
    problemPicker,
    problemSettings,
    languageEditors,
    selectedLanguages,
    totalProblemMinutes,
    aiVoiceLabel,
    scoringAgendaLabel,
    scoringAgendaDescription,
    filteredCriteria,
    validationIssues,
    canSave,
    trackOptions,
    aiVoiceOptions,
    scoringAgendaOptions,
    scoringCriteriaOptions,
    languageOptions,
    setName,
    setTrack,
    setDescription,
    setDurationMinutes,
    setTagInput,
    addTag,
    removeTag,
    setProblemPicker,
    addProblem,
    removeProblem,
    moveProblem,
    toggleProblemLanguage,
    toggleLanguageEditor,
    setAiVoice,
    setScoringAgenda,
    setAiInstruction,
    toggleCriterion,
    setCriteriaSearch,
    toggleCriteriaExpanded,
    setAllowInterviewerResults,
    saveTest,
  } = useTestEditor({
    workspaceId: workspace.workspaceId,
    testId,
    canEdit,
    onError: (message) => push(message, 'error'),
  })

  const setBreadcrumbOverride = breadcrumb?.setBreadcrumbOverride

  useEffect(() => {
    if (!setBreadcrumbOverride) return
    const label = name.trim() || (isNew ? 'New test' : 'Test')
    const editorPath = isNew ? `${listPath}/new` : `${listPath}/${testId}`
    setBreadcrumbOverride([
      { label: 'Tests', to: listPath },
      { label, to: editorPath },
    ])
    return () => setBreadcrumbOverride(null)
  }, [isNew, listPath, name, setBreadcrumbOverride, testId])

  const handleSave = async (nextStatus: 'draft' | 'active') => {
    const res = await saveTest(nextStatus)
    if (!res) return
    push(nextStatus === 'draft' ? 'Draft saved' : 'Test saved', 'success')
    if (isNew) {
      navigate(`${listPath}/${res.id}`)
    }
  }

  return (
    <div className="panel">
      <div className="panel-header test-editor-header">
        <div className="panel-title">
          <div className="eyebrow">Tests</div>
          <h2 style={{ margin: '6px 0' }}>{isNew ? 'Create test' : 'Edit test'}</h2>
          <p className="helper">
            {isNew
              ? 'Select problems and configure AI settings.'
              : 'Update problems, AI settings, and scoring criteria.'}
          </p>
        </div>
        <div className="editor-actions">
          <Link className="button ghost small" to={listPath}>
            Back to list
          </Link>
          {canEdit ? (
            <>
              <Button className="small" variant="ghost" disabled={!canSave} onClick={() => handleSave('draft')}>
                Save draft
              </Button>
              <Button className="small" variant="primary" disabled={!canSave} onClick={() => handleSave('active')}>
                Save
              </Button>
            </>
          ) : null}
        </div>
      </div>

      {isReadOnly ? (
        <div className="subtle-card" style={{ marginTop: 10 }}>
          You have view-only access to this test. Ask an admin to make changes.
        </div>
      ) : null}

      {error ? (
        <div className="subtle-card" style={{ marginTop: 10 }}>
          {error}
        </div>
      ) : null}

      <div className="test-editor-grid">
        <div className="test-editor-main">
          <TestDetailsSection
            loading={loading}
            status={status}
            name={name}
            track={track}
            description={description}
            durationMinutes={durationMinutes}
            tags={tags}
            tagInput={tagInput}
            isReadOnly={isReadOnly}
            trackOptions={trackOptions}
            onNameChange={setName}
            onTrackChange={setTrack}
            onDurationChange={setDurationMinutes}
            onDescriptionChange={setDescription}
            onTagInputChange={setTagInput}
            onAddTag={addTag}
            onRemoveTag={removeTag}
          />

          <TestProblemsSection
            selectedProblems={selectedProblems}
            availableProblems={availableProblems}
            problemPicker={problemPicker}
            problemSettings={problemSettings}
            languageEditors={languageEditors}
            languageOptions={languageOptions}
            isReadOnly={isReadOnly}
            onProblemPickerChange={setProblemPicker}
            onAddProblem={addProblem}
            onMoveProblem={moveProblem}
            onRemoveProblem={removeProblem}
            onToggleLanguageEditor={toggleLanguageEditor}
            onToggleProblemLanguage={toggleProblemLanguage}
          />

          <TestAISettingsSection
            aiVoice={aiVoice}
            scoringAgenda={scoringAgenda}
            aiInstruction={aiInstruction}
            scoringCriteria={scoringCriteria}
            criteriaSearch={criteriaSearch}
            criteriaExpanded={criteriaExpanded}
            scoringAgendaDescription={scoringAgendaDescription}
            allowInterviewerResults={allowInterviewerResults}
            isReadOnly={isReadOnly}
            aiVoiceOptions={aiVoiceOptions}
            scoringAgendaOptions={scoringAgendaOptions}
            criteriaOptions={scoringCriteriaOptions}
            filteredCriteria={filteredCriteria}
            onAiVoiceChange={setAiVoice}
            onScoringAgendaChange={setScoringAgenda}
            onInstructionChange={setAiInstruction}
            onCriteriaSearchChange={setCriteriaSearch}
            onToggleCriteriaExpanded={toggleCriteriaExpanded}
            onToggleCriterion={toggleCriterion}
            onAllowInterviewerResultsChange={setAllowInterviewerResults}
            onPlayVoice={() => push('Voice preview coming soon.', 'success')}
          />
        </div>

        <TestSummary
          track={track}
          status={status}
          problemsCount={selectedProblems.length}
          totalProblemMinutes={totalProblemMinutes}
          selectedLanguagesCount={selectedLanguages.length}
          durationMinutes={durationMinutes}
          aiVoiceLabel={aiVoiceLabel}
          scoringAgendaLabel={scoringAgendaLabel}
          scoringCriteriaCount={scoringCriteria.length}
          allowInterviewerResults={allowInterviewerResults}
          validationIssues={validationIssues}
        />
      </div>
    </div>
  )
}

export default TestEditorPage
