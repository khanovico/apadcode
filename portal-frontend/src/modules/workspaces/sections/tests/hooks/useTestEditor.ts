import { useEffect, useMemo, useRef, useState } from 'react'
import { workspaceApi, type Problem, type TestConfig, type TestTemplate } from '@modules/workspaces/api'
import type { ScoringCriterionOption, SelectOption } from '../constants'

type UseTestEditorArgs = {
  workspaceId?: string
  testId?: string
  canEdit: boolean
  onError: (message: string) => void
}

const toSelectOptions = (items: Array<{ id: string; name: string }>) =>
  items.map((item) => ({ label: item.name, value: item.id }))

const withFallbackOption = (options: SelectOption[], value: string) => {
  if (!value) return options
  if (options.some((option) => option.value === value)) return options
  return [{ label: value, value }, ...options]
}

const truncateOptionDescription = (value: string, maxLength = 54) => {
  const normalized = value.trim().replace(/\s+/g, ' ')
  if (normalized.length <= maxLength) return normalized
  return `${normalized.slice(0, maxLength)}...`
}

const useTestEditor = ({ workspaceId, testId, canEdit, onError }: UseTestEditorArgs) => {
  const isNew = !testId
  const isReadOnly = !canEdit
  const onErrorRef = useRef(onError)

  useEffect(() => {
    onErrorRef.current = onError
  }, [onError])

  const [loading, setLoading] = useState(false)
  const [saving, setSaving] = useState(false)
  const [error, setError] = useState<string | null>(null)
  const [status, setStatus] = useState<TestTemplate['status']>('draft')

  const [name, setName] = useState('')
  const [track, setTrack] = useState('')
  const [description, setDescription] = useState('')
  const [tags, setTags] = useState<string[]>([])
  const [tagInput, setTagInput] = useState('')

  const [aiVoice, setAiVoice] = useState('')
  const [scoringAgenda, setScoringAgenda] = useState('')
  const [scoringCriteria, setScoringCriteria] = useState<string[]>([])
  const [aiInstruction, setAiInstruction] = useState('')
  const [allowInterviewerResults, setAllowInterviewerResults] = useState(true)

  const [problems, setProblems] = useState<Problem[]>([])
  const [selectedProblems, setSelectedProblems] = useState<Problem[]>([])
  const [problemIds, setProblemIds] = useState<string[]>([])
  const [criteriaSearch, setCriteriaSearch] = useState('')
  const [criteriaExpanded, setCriteriaExpanded] = useState(false)
  const [config, setConfig] = useState<TestConfig | null>(null)
  const [configLoading, setConfigLoading] = useState(false)
  const [problemsLoading, setProblemsLoading] = useState(false)
  const maxProblemsPerTest = config?.maxProblemsPerTest || 0
  const maxCriteriaPerTest = config?.maxCriteriaPerTest || 0

  useEffect(() => {
    if (!workspaceId) return
    setConfigLoading(true)
    workspaceApi
      .getTestConfig(workspaceId)
      .then((res) => setConfig(res))
      .catch((err: unknown) => {
        const msg = err instanceof Error ? err.message : 'Failed to load test config'
        onErrorRef.current(msg)
      })
      .finally(() => setConfigLoading(false))
  }, [workspaceId])

  useEffect(() => {
    if (!workspaceId) return
    setProblemsLoading(true)
    workspaceApi
      .listProblems(workspaceId, 1, 200, { latest: true })
      .then((res) => setProblems(res.items))
      .catch((err: unknown) => {
        const msg = err instanceof Error ? err.message : 'Failed to load problems'
        onErrorRef.current(msg)
      })
      .finally(() => setProblemsLoading(false))
  }, [workspaceId])

  useEffect(() => {
    if (!problemIds.length) {
      if (selectedProblems.length) setSelectedProblems([])
      return
    }
    if (!problems.length) return
    const lookup = new Map(problems.map((problem) => [problem.id, problem]))
    const next = problemIds.map((id) => lookup.get(id)).filter(Boolean) as Problem[]
    setSelectedProblems(next)
  }, [problemIds, problems, selectedProblems.length])

  useEffect(() => {
    if (!config) return
    if (!track && config.tracks.length > 0) {
      setTrack(config.tracks[0].id)
    }
    if (!aiVoice && config.aiVoices.length > 0) {
      setAiVoice(config.aiVoices[0].id)
    }
    if (!scoringAgenda && config.scoringAgendas.length > 0) {
      setScoringAgenda(config.scoringAgendas[0].id)
    }
    if (scoringCriteria.length === 0 && config.scoringCriteria.length > 0) {
      const limit = maxCriteriaPerTest > 0 ? maxCriteriaPerTest : 5
      setScoringCriteria(config.scoringCriteria.slice(0, limit).map((criterion) => criterion.id))
    }
  }, [aiVoice, config, maxCriteriaPerTest, scoringAgenda, scoringCriteria.length, track])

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
        setTrack(test.track || '')
        setAiVoice(test.aiVoice || '')
        setScoringAgenda(test.scoringAgenda || '')
        setScoringCriteria(test.scoringCriteria || [])
        setAiInstruction(test.instructions || '')
        setAllowInterviewerResults(test.allowInterviewerResults ?? true)
        setStatus(test.status)
        setProblemIds(test.problemIds || [])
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

  const addProblems = (ids: string[]) => {
    if (isReadOnly || ids.length === 0) return

    const lookup = new Map(problems.map((problem) => [problem.id, problem]))
    const uniqueIncoming = new Set<string>()
    const newIDs: string[] = []

    ids.forEach((id) => {
      if (uniqueIncoming.has(id)) return
      uniqueIncoming.add(id)
      if (!lookup.has(id)) return
      if (problemIds.includes(id)) return
      newIDs.push(id)
    })

    if (newIDs.length === 0) return

    let allowedIDs = newIDs
    if (maxProblemsPerTest > 0) {
      const remaining = maxProblemsPerTest - problemIds.length
      if (remaining <= 0) {
        onErrorRef.current(`You can add up to ${maxProblemsPerTest} problems per test.`)
        return
      }
      if (newIDs.length > remaining) {
        allowedIDs = newIDs.slice(0, remaining)
        const suffix = allowedIDs.length === 1 ? '' : 's'
        onErrorRef.current(
          `Only ${allowedIDs.length} problem${suffix} added. You can add up to ${maxProblemsPerTest} problems per test.`,
        )
      }
    }

    setSelectedProblems((prev) => {
      const next = [...prev]
      allowedIDs.forEach((id) => {
        const match = lookup.get(id)
        if (!match) return
        if (next.some((item) => item.id === match.id)) return
        next.push(match)
      })
      return next
    })
    setProblemIds((prev) => {
      const next = [...prev]
      allowedIDs.forEach((id) => {
        if (next.includes(id)) return
        if (!lookup.has(id)) return
        next.push(id)
      })
      return next
    })
  }

  const removeProblem = (id: string) => {
    if (isReadOnly) return
    setSelectedProblems((prev) => prev.filter((problem) => problem.id !== id))
    setProblemIds((prev) => prev.filter((pid) => pid !== id))
  }

  const moveProblem = (index: number, direction: number) => {
    if (isReadOnly) return
    setSelectedProblems((prev) => {
      const nextIndex = index + direction
      if (nextIndex < 0 || nextIndex >= prev.length) return prev
      const next = [...prev]
      const temp = next[index]
      next[index] = next[nextIndex]
      next[nextIndex] = temp
      return next
    })
    setProblemIds((prev) => {
      const nextIndex = index + direction
      if (nextIndex < 0 || nextIndex >= prev.length) return prev
      const next = [...prev]
      const temp = next[index]
      next[index] = next[nextIndex]
      next[nextIndex] = temp
      return next
    })
  }

  const toggleCriterion = (value: string) => {
    if (isReadOnly) return
    setScoringCriteria((prev) => {
      if (prev.includes(value)) return prev.filter((item) => item !== value)
      if (maxCriteriaPerTest > 0 && prev.length >= maxCriteriaPerTest) {
        onErrorRef.current(`You can select up to ${maxCriteriaPerTest} scoring criteria.`)
        return prev
      }
      return [...prev, value]
    })
  }

  const toggleCriteriaExpanded = () => {
    setCriteriaExpanded((prev) => !prev)
  }

  const selectedLanguages = useMemo(() => {
    const set = new Set<string>()
    selectedProblems.forEach((problem) => {
      const langs = problem.languages || []
      langs.forEach((lang) => {
        if (!lang.language || !lang.code) return
        set.add(lang.language)
      })
    })
    return Array.from(set)
  }, [selectedProblems])

  const totalProblemMinutes = useMemo(
    () => selectedProblems.reduce((sum, problem) => sum + problem.timeLimitMinutes, 0),
    [selectedProblems],
  )

  const trackOptions = useMemo(() => {
    const base = toSelectOptions(config?.tracks || [])
    return withFallbackOption(base, track)
  }, [config, track])

  const aiVoiceOptions = useMemo(() => {
    const base = toSelectOptions(config?.aiVoices || [])
    return withFallbackOption(base, aiVoice)
  }, [aiVoice, config])

  const scoringAgendaOptions = useMemo(() => {
    const base = (config?.scoringAgendas || []).map((agenda) => ({
      label: agenda.agenda,
      value: agenda.id,
      metaLabel: agenda.description ? truncateOptionDescription(agenda.description) : undefined,
      metaClassName: 'dropdown-item-meta-inline',
      metaTitle: agenda.description || undefined,
    }))
    return withFallbackOption(base, scoringAgenda)
  }, [config, scoringAgenda])

  const scoringCriteriaOptions: ScoringCriterionOption[] = useMemo(
    () =>
      (config?.scoringCriteria || []).map((criterion) => ({
        value: criterion.id,
        label: criterion.name,
        description: criterion.description,
      })),
    [config],
  )

  const aiVoiceLabel = useMemo(() => {
    const match = (config?.aiVoices || []).find((option) => option.id === aiVoice)
    return match?.name || aiVoice
  }, [aiVoice, config])

  const trackLabel = useMemo(() => {
    const match = (config?.tracks || []).find((option) => option.id === track)
    return match?.name || track
  }, [config, track])

  const scoringAgendaLabel = useMemo(() => {
    const match = (config?.scoringAgendas || []).find((option) => option.id === scoringAgenda)
    return match?.agenda || scoringAgenda
  }, [config, scoringAgenda])

  const scoringAgendaDescription = useMemo(() => {
    const match = (config?.scoringAgendas || []).find((option) => option.id === scoringAgenda)
    return match?.description || ''
  }, [config, scoringAgenda])

  const filteredCriteria = useMemo(() => {
    const query = criteriaSearch.trim().toLowerCase()
    if (!query) return scoringCriteriaOptions
    return scoringCriteriaOptions.filter(
      (criterion) =>
        criterion.label.toLowerCase().includes(query) || criterion.description.toLowerCase().includes(query),
    )
  }, [criteriaSearch, scoringCriteriaOptions])

  const validationIssues = useMemo(() => {
    const issues: string[] = []
    if (!name.trim()) issues.push('Add a test name.')
    if (!track) issues.push('Select a track.')
    if (selectedProblems.length === 0) issues.push('Add at least one problem.')
    if (maxProblemsPerTest > 0 && selectedProblems.length > maxProblemsPerTest) {
      issues.push(`Use at most ${maxProblemsPerTest} problems per test.`)
    }
    if (maxCriteriaPerTest > 0 && scoringCriteria.length > maxCriteriaPerTest) {
      issues.push(`Use at most ${maxCriteriaPerTest} scoring criteria per test.`)
    }
    if (config && scoringCriteria.length === 0) issues.push('Select at least one scoring criteria.')
    return issues
  }, [config, maxCriteriaPerTest, maxProblemsPerTest, name, scoringCriteria.length, selectedProblems.length, track])

  const canSave = canEdit && validationIssues.length === 0 && !saving && !!config

  const saveTest = async (nextStatus: TestTemplate['status']) => {
    if (!workspaceId || !canEdit) return null
    if (validationIssues.length) {
      onErrorRef.current('Fix validation issues before saving.')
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
        status: nextStatus,
        problemIds,
        aiVoice,
        instructions: aiInstruction.trim(),
        scoringAgenda,
        scoringCriteria,
        allowInterviewerResults,
      })
      setStatus(res.status)
      return res
    } catch (err: unknown) {
      const msg = err instanceof Error ? err.message : 'Failed to save test'
      onErrorRef.current(msg)
      return null
    } finally {
      setSaving(false)
    }
  }

  return {
    isNew,
    isReadOnly,
    loading: loading || configLoading || problemsLoading,
    problemsLoading,
    saving,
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
    allProblems: problems,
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
    trackOptions,
    aiVoiceOptions,
    scoringAgendaOptions,
    scoringCriteriaOptions,
  }
}

export default useTestEditor
