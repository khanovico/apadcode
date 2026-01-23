import { useEffect, useMemo, useState } from 'react'
import { workspaceApi, type TestTemplate } from '@modules/workspaces/api'
import {
  AI_VOICE_OPTIONS,
  DEFAULT_PROBLEM_LANGUAGES,
  DEFAULT_SCORING_CRITERIA,
  LANGUAGE_OPTIONS,
  PROBLEM_LIBRARY,
  SCORING_AGENDA_OPTIONS,
  SCORING_AGENDAS,
  SCORING_CRITERIA,
  TRACK_OPTIONS,
  type ProblemOption,
  type ProblemSettings,
} from '../constants'

type UseTestEditorArgs = {
  workspaceId?: string
  testId?: string
  canEdit: boolean
  onError: (message: string) => void
}

const getNextProblemId = (selected: ProblemOption[]) => {
  const selectedIds = new Set(selected.map((problem) => problem.id))
  const next = PROBLEM_LIBRARY.find((problem) => !selectedIds.has(problem.id))
  return next?.id || ''
}

const buildProblemSettings = (problems: ProblemOption[], problemLanguages?: Record<string, string[]>) => {
  return Object.fromEntries(
    problems.map((problem) => [
      problem.id,
      {
        languages:
          problemLanguages?.[problem.id] && problemLanguages[problem.id].length > 0
            ? problemLanguages[problem.id]
            : [...DEFAULT_PROBLEM_LANGUAGES],
      },
    ]),
  )
}

const useTestEditor = ({ workspaceId, testId, canEdit, onError }: UseTestEditorArgs) => {
  const isNew = !testId
  const isReadOnly = !canEdit
  const initialProblems = PROBLEM_LIBRARY.slice(0, 2)

  const [loading, setLoading] = useState(false)
  const [saving, setSaving] = useState(false)
  const [error, setError] = useState<string | null>(null)
  const [status, setStatus] = useState<TestTemplate['status']>('draft')

  const [name, setName] = useState('')
  const [track, setTrack] = useState(TRACK_OPTIONS[0].value)
  const [description, setDescription] = useState('')
  const [durationMinutes, setDurationMinutes] = useState(60)
  const [tags, setTags] = useState<string[]>([])
  const [tagInput, setTagInput] = useState('')

  const [aiVoice, setAiVoice] = useState(AI_VOICE_OPTIONS[0].value)
  const [scoringAgenda, setScoringAgenda] = useState(SCORING_AGENDAS[0].value)
  const [scoringCriteria, setScoringCriteria] = useState<string[]>(DEFAULT_SCORING_CRITERIA)
  const [aiInstruction, setAiInstruction] = useState('')
  const [allowInterviewerResults, setAllowInterviewerResults] = useState(true)

  const [selectedProblems, setSelectedProblems] = useState<ProblemOption[]>(initialProblems)
  const [problemPicker, setProblemPicker] = useState(getNextProblemId(initialProblems))
  const [problemSettings, setProblemSettings] = useState<ProblemSettings>(() => buildProblemSettings(initialProblems))
  const [languageEditors, setLanguageEditors] = useState<Record<string, boolean>>({})
  const [criteriaSearch, setCriteriaSearch] = useState('')
  const [criteriaExpanded, setCriteriaExpanded] = useState(false)

  const availableProblems = useMemo(
    () => PROBLEM_LIBRARY.filter((problem) => !selectedProblems.some((selected) => selected.id === problem.id)),
    [selectedProblems],
  )

  useEffect(() => {
    if (!availableProblems.length) {
      setProblemPicker('')
      return
    }
    if (problemPicker && availableProblems.some((problem) => problem.id === problemPicker)) return
    setProblemPicker(availableProblems[0].id)
  }, [availableProblems, problemPicker])

  useEffect(() => {
    setProblemSettings((prev) => {
      const next: ProblemSettings = {}
      selectedProblems.forEach((problem) => {
        next[problem.id] = prev[problem.id] || { languages: [...DEFAULT_PROBLEM_LANGUAGES] }
      })
      return next
    })
  }, [selectedProblems])

  useEffect(() => {
    if (!workspaceId || !testId) return
    setLoading(true)
    setError(null)
    workspaceApi
      .getTest(workspaceId, testId)
      .then((test) => {
        setName(test.name)
        setDescription(test.description || '')
        setTags(test.tags || [])
        setTrack(test.track)
        setDurationMinutes(test.durationMinutes)
        setAiVoice(test.aiVoice || AI_VOICE_OPTIONS[0].value)
        setScoringAgenda(test.scoringAgenda || SCORING_AGENDAS[0].value)
        setScoringCriteria(test.scoringCriteria || DEFAULT_SCORING_CRITERIA)
        setAiInstruction(test.instructions || '')
        setAllowInterviewerResults(test.allowInterviewerResults ?? true)
        setStatus(test.status)
        if (test.problemCount) {
          const nextProblems = PROBLEM_LIBRARY.slice(0, Math.max(1, test.problemCount))
          setSelectedProblems(nextProblems)
          setProblemSettings(buildProblemSettings(nextProblems, test.problemLanguages))
        }
      })
      .catch((err: unknown) => {
        const msg = err instanceof Error ? err.message : 'Failed to load test'
        setError(msg)
      })
      .finally(() => setLoading(false))
  }, [workspaceId, testId])

  const addTag = () => {
    if (isReadOnly) return
    const trimmed = tagInput.trim()
    if (!trimmed || tags.includes(trimmed)) return
    setTags((prev) => [...prev, trimmed])
    setTagInput('')
  }

  const removeTag = (tag: string) => {
    if (isReadOnly) return
    setTags((prev) => prev.filter((item) => item !== tag))
  }

  const toggleProblemLanguage = (problemId: string, lang: string) => {
    if (isReadOnly) return
    setProblemSettings((prev) => {
      const current = prev[problemId]?.languages || []
      const next = current.includes(lang) ? current.filter((item) => item !== lang) : [...current, lang]
      return { ...prev, [problemId]: { languages: next } }
    })
  }

  const toggleLanguageEditor = (problemId: string) => {
    if (isReadOnly) return
    setLanguageEditors((prev) => ({ ...prev, [problemId]: !prev[problemId] }))
  }

  const addProblem = () => {
    if (isReadOnly || !problemPicker) return
    const match = PROBLEM_LIBRARY.find((problem) => problem.id === problemPicker)
    if (!match || selectedProblems.some((problem) => problem.id === match.id)) return
    const next = [...selectedProblems, match]
    setSelectedProblems(next)
    setProblemPicker(getNextProblemId(next))
  }

  const removeProblem = (id: string) => {
    if (isReadOnly) return
    setSelectedProblems((prev) => prev.filter((problem) => problem.id !== id))
  }

  const moveProblem = (index: number, direction: number) => {
    if (isReadOnly) return
    const nextIndex = index + direction
    if (nextIndex < 0 || nextIndex >= selectedProblems.length) return
    const next = [...selectedProblems]
    const temp = next[index]
    next[index] = next[nextIndex]
    next[nextIndex] = temp
    setSelectedProblems(next)
  }

  const toggleCriterion = (value: string) => {
    if (isReadOnly) return
    setScoringCriteria((prev) => (prev.includes(value) ? prev.filter((item) => item !== value) : [...prev, value]))
  }

  const toggleCriteriaExpanded = () => {
    setCriteriaExpanded((prev) => !prev)
  }

  const selectedLanguages = useMemo(() => {
    const set = new Set<string>()
    selectedProblems.forEach((problem) => {
      const langs = problemSettings[problem.id]?.languages || []
      langs.forEach((lang) => set.add(lang))
    })
    return Array.from(set)
  }, [problemSettings, selectedProblems])

  const totalProblemMinutes = useMemo(
    () => selectedProblems.reduce((sum, problem) => sum + problem.timeLimitMinutes, 0),
    [selectedProblems],
  )

  const aiVoiceLabel = useMemo(() => {
    return AI_VOICE_OPTIONS.find((option) => option.value === aiVoice)?.label || aiVoice
  }, [aiVoice])

  const scoringAgendaLabel = useMemo(() => {
    return SCORING_AGENDAS.find((option) => option.value === scoringAgenda)?.label || scoringAgenda
  }, [scoringAgenda])

  const scoringAgendaDescription = useMemo(() => {
    return SCORING_AGENDAS.find((option) => option.value === scoringAgenda)?.description || ''
  }, [scoringAgenda])

  const filteredCriteria = useMemo(() => {
    const query = criteriaSearch.trim().toLowerCase()
    if (!query) return SCORING_CRITERIA
    return SCORING_CRITERIA.filter(
      (criterion) =>
        criterion.label.toLowerCase().includes(query) || criterion.description.toLowerCase().includes(query),
    )
  }, [criteriaSearch])

  const validationIssues = useMemo(() => {
    const issues: string[] = []
    if (!name.trim()) issues.push('Add a test name.')
    if (!track) issues.push('Select a track.')
    if (selectedProblems.length === 0) issues.push('Add at least one problem.')
    if (durationMinutes <= 0) issues.push('Set a valid duration.')
    if (selectedProblems.some((problem) => (problemSettings[problem.id]?.languages || []).length === 0)) {
      issues.push('Pick at least one language per problem.')
    }
    if (scoringCriteria.length === 0) issues.push('Select at least one scoring criteria.')
    return issues
  }, [durationMinutes, name, problemSettings, scoringCriteria.length, selectedProblems, track])

  const canSave = canEdit && validationIssues.length === 0 && !saving

  const saveTest = async (nextStatus: TestTemplate['status']) => {
    if (!workspaceId || !canEdit) return null
    if (validationIssues.length) {
      onError('Fix validation issues before saving.')
      return null
    }
    try {
      setSaving(true)
      const res = await workspaceApi.saveTest(workspaceId, {
        id: testId,
        name: name.trim(),
        description: description.trim(),
        tags,
        track,
        durationMinutes,
        status: nextStatus,
        languages: selectedLanguages,
        problemCount: selectedProblems.length,
        aiVoice,
        instructions: aiInstruction.trim(),
        scoringAgenda,
        scoringCriteria,
        allowInterviewerResults,
        problemLanguages: Object.fromEntries(
          selectedProblems.map((problem) => [problem.id, problemSettings[problem.id]?.languages || []]),
        ),
      })
      setStatus(res.status)
      return res
    } catch (err: unknown) {
      const msg = err instanceof Error ? err.message : 'Failed to save test'
      onError(msg)
      return null
    } finally {
      setSaving(false)
    }
  }

  return {
    isNew,
    isReadOnly,
    loading,
    saving,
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
    trackOptions: TRACK_OPTIONS,
    aiVoiceOptions: AI_VOICE_OPTIONS,
    scoringAgendaOptions: SCORING_AGENDA_OPTIONS,
    scoringCriteriaOptions: SCORING_CRITERIA,
    languageOptions: LANGUAGE_OPTIONS,
  }
}

export default useTestEditor
