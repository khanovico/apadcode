import { useEffect, useRef, useState } from 'react'
import { Link, useNavigate, useOutletContext, useParams } from 'react-router-dom'
import Button from '@ui/components/Button'
import { PERMISSIONS } from '@consts/permissions'
import { useToast } from '@ui/components/ToastContext'
import { WORKSPACE_ROUTES } from '@consts/routePaths'
import { workspaceApi, type WorkspaceMembership } from '@modules/workspaces/api'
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
  const listPath = WORKSPACE_ROUTES.tests(workspace.workspaceId)
  const canEdit = hasRolePermission(workspace.role, PERMISSIONS.TEST_EDIT)
  const [voicePreviewLoading, setVoicePreviewLoading] = useState(false)
  const voicePreviewAudioRef = useRef<HTMLAudioElement | null>(null)
  const voicePreviewUrlRef = useRef<string | null>(null)

  const {
    isNew,
    isReadOnly,
    loading,
    problemsLoading,
    error,
    status,
    name,
    track,
    description,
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
    allProblems,
    maxProblemsPerTest,
    maxCriteriaPerTest,
    selectedLanguages,
    totalProblemMinutes,
    trackLabel,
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
    setName,
    setTrack,
    setDescription,
    setTagInput,
    addTag,
    removeTag,
    addProblems,
    removeProblem,
    moveProblem,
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

  const handleSave = async (nextStatus: 'draft' | 'public') => {
    const res = await saveTest(nextStatus)
    if (!res) return
    push(nextStatus === 'draft' ? 'Draft saved' : 'Test saved', 'success')
    navigate(listPath)
  }

  const saveTooltip = validationIssues.length ? validationIssues.join(' ') : ''

  useEffect(() => {
    return () => {
      if (voicePreviewAudioRef.current) {
        voicePreviewAudioRef.current.pause()
        voicePreviewAudioRef.current.src = ''
      }
      if (voicePreviewUrlRef.current) {
        URL.revokeObjectURL(voicePreviewUrlRef.current)
      }
    }
  }, [])

  const handlePlayVoice = async () => {
    if (!workspace.workspaceId || !aiVoice || voicePreviewLoading) return
    setVoicePreviewLoading(true)
    try {
      const blob = await workspaceApi.getTestVoicePreview(workspace.workspaceId, aiVoice)
      if (!blob || blob.size === 0) {
        throw new Error('Voice preview is empty')
      }

      if (voicePreviewAudioRef.current) {
        voicePreviewAudioRef.current.pause()
        voicePreviewAudioRef.current.src = ''
      }
      if (voicePreviewUrlRef.current) {
        URL.revokeObjectURL(voicePreviewUrlRef.current)
        voicePreviewUrlRef.current = null
      }

      const objectURL = URL.createObjectURL(blob)
      voicePreviewUrlRef.current = objectURL
      const audio = new Audio(objectURL)
      voicePreviewAudioRef.current = audio
      await audio.play()
    } catch (err: unknown) {
      const msg = err instanceof Error ? err.message : 'Failed to play voice sample'
      push(msg, 'error')
    } finally {
      setVoicePreviewLoading(false)
    }
  }

  return (
    <div className="panel">
      <div className="panel-header test-editor-header">
        <div className="panel-title">
          <div className="eyebrow">Tests</div>
          <div className="test-editor-title-row">
            <h2 style={{ margin: '6px 0' }}>{isNew ? 'Create test' : 'Edit test'}</h2>
            <span className="chip subtle">{totalProblemMinutes} min</span>
          </div>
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
              <span title={!canSave ? saveTooltip : ''}>
                <Button className="small" variant="ghost" disabled={!canSave} onClick={() => handleSave('draft')}>
                  Save draft
                </Button>
              </span>
              <span title={!canSave ? saveTooltip : ''}>
                <Button className="small" variant="primary" disabled={!canSave} onClick={() => handleSave('public')}>
                  Publish
                </Button>
              </span>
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
            tags={tags}
            tagInput={tagInput}
            isReadOnly={isReadOnly}
            trackOptions={trackOptions}
            onNameChange={setName}
            onTrackChange={setTrack}
            onDescriptionChange={setDescription}
            onTagInputChange={setTagInput}
            onAddTag={addTag}
            onRemoveTag={removeTag}
          />

          <TestProblemsSection
            selectedProblems={selectedProblems}
            allProblems={allProblems}
            maxProblemsPerTest={maxProblemsPerTest}
            isLoading={problemsLoading}
            isReadOnly={isReadOnly}
            onAddProblems={addProblems}
            onMoveProblem={moveProblem}
            onRemoveProblem={removeProblem}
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
            maxCriteriaPerTest={maxCriteriaPerTest}
            isReadOnly={isReadOnly}
            voicePreviewLoading={voicePreviewLoading}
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
            onPlayVoice={() => {
              void handlePlayVoice()
            }}
          />
        </div>

        <TestSummary
          track={trackLabel || track}
          status={status}
          problemsCount={selectedProblems.length}
          totalProblemMinutes={totalProblemMinutes}
          selectedLanguagesCount={selectedLanguages.length}
          durationMinutes={totalProblemMinutes}
          aiVoiceLabel={aiVoiceLabel}
          scoringAgendaLabel={scoringAgendaLabel}
          scoringCriteriaCount={scoringCriteria.length}
          maxCriteriaPerTest={maxCriteriaPerTest}
          allowInterviewerResults={allowInterviewerResults}
          validationIssues={validationIssues}
        />
      </div>
    </div>
  )
}

export default TestEditorPage
