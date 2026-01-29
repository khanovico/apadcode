import { useEffect, useMemo, useRef, useState } from 'react'
import { Problem, workspaceApi } from '@modules/workspaces/api'
import { PROBLEM_LANGUAGE_OPTIONS } from '../constants'

type Sample = { in: string; out: string }

type Params = {
  workspaceId: string
  problemId?: string
  onError: (message: string) => void
}

type Snapshot = {
  title: string
  difficulty: string
  tags: string[]
  timeLimit: number
  description: string
  inputSpec: string
  outputSpec: string
  constraints: string
  samples: Sample[]
  languages: Array<{ language: string; code: string }>
}

const LANGUAGE_VALUE_SET = new Set(PROBLEM_LANGUAGE_OPTIONS.map((option) => option.value))

const buildSnapshotFromProblem = (problem: Problem): Snapshot => {
  const mappedSamples = (problem.samples || []).map((s) => ({ in: s.input, out: s.output }))
  const mappedLanguages = (problem.languages || [])
    .map((lang) => ({
      language: lang.language?.trim().toLowerCase() || '',
      code: lang.code || '',
    }))
    .filter((lang) => lang.language && lang.code && lang.code.trim() && LANGUAGE_VALUE_SET.has(lang.language))
    .sort((a, b) => a.language.localeCompare(b.language))
  return {
    title: problem.title || '',
    difficulty: problem.difficulty || 'medium',
    tags: problem.tags || [],
    timeLimit: problem.timeLimitMinutes || 60,
    description: problem.description || '',
    inputSpec: problem.inputSpec || '',
    outputSpec: problem.outputSpec || '',
    constraints: problem.constraints || '',
    samples: mappedSamples.length > 0 ? mappedSamples : [{ in: '', out: '' }],
    languages: mappedLanguages,
  }
}

const useProblemEditor = ({ workspaceId, problemId, onError }: Params) => {
  const onErrorRef = useRef(onError)
  const isNew = !problemId
  const [title, setTitle] = useState('')
  const [status, setStatus] = useState<'draft' | 'published'>('draft')
  const [version, setVersion] = useState(1)
  const [difficulty, setDifficulty] = useState<'easy' | 'medium' | 'hard'>('medium')
  const [tags, setTags] = useState<string[]>([])
  const [tagInput, setTagInput] = useState('')
  const [timeLimit, setTimeLimit] = useState(60)
  const [description, setDescription] = useState('')
  const [inputSpec, setInputSpec] = useState('')
  const [outputSpec, setOutputSpec] = useState('')
  const [constraints, setConstraints] = useState('')
  const [samples, setSamples] = useState<Sample[]>([{ in: '', out: '' }])
  const [languageCodes, setLanguageCodes] = useState<Record<string, string>>({})
  const [activeLanguage, setActiveLanguage] = useState(PROBLEM_LANGUAGE_OPTIONS[0]?.value || '')
  const [saving, setSaving] = useState(false)
  const savingRef = useRef(false)
  const [loading, setLoading] = useState(!isNew)
  const [publishing, setPublishing] = useState(false)
  const publishingRef = useRef(false)
  const [baseline, setBaseline] = useState<Snapshot | null>(null)

  useEffect(() => {
    onErrorRef.current = onError
  }, [onError])

  const snapshot = useMemo<Snapshot>(
    () => ({
      title,
      difficulty,
      tags,
      timeLimit,
      description,
      inputSpec,
      outputSpec,
      constraints,
      samples,
      languages: Object.entries(languageCodes)
        .map(([language, code]) => ({ language, code }))
        .filter((lang) => lang.language && lang.code && lang.code.trim())
        .sort((a, b) => a.language.localeCompare(b.language)),
    }),
    [title, difficulty, tags, timeLimit, description, inputSpec, outputSpec, constraints, samples, languageCodes],
  )

  const hasChanges = useMemo(() => {
    if (!baseline) return false
    return JSON.stringify(snapshot) !== JSON.stringify(baseline)
  }, [snapshot, baseline])

  const hasValidSample = useMemo(
    () => samples.some((sample) => sample.in.trim() !== '' && sample.out.trim() !== ''),
    [samples],
  )

  useEffect(() => {
    if (isNew && !baseline) {
      setBaseline(snapshot)
    }
  }, [isNew, baseline, snapshot])

  const addTag = () => {
    const value = tagInput.trim()
    if (!value || tags.includes(value)) return
    setTags((current) => [...current, value])
    setTagInput('')
  }

  const removeTag = (tag: string) => setTags((current) => current.filter((item) => item !== tag))

  const updateSample = (idx: number, key: 'in' | 'out', value: string) => {
    setSamples((prev) => prev.map((s, i) => (i === idx ? { ...s, [key]: value } : s)))
  }

  const addSample = () => setSamples((prev) => [...prev, { in: '', out: '' }])
  const removeSample = (idx: number) => setSamples((prev) => prev.filter((_, i) => i !== idx))
  const setLanguageCode = (language: string, code: string) => {
    const normalized = language.trim().toLowerCase()
    if (!normalized || !LANGUAGE_VALUE_SET.has(normalized)) return
    setLanguageCodes((prev) => ({
      ...prev,
      [normalized]: code,
    }))
  }

  const preview = useMemo(
    () => ({
      title: title || 'Untitled problem',
      difficulty,
      description,
      input: inputSpec,
      output: outputSpec,
      constraints,
      samples,
      tags,
      timeLimit,
    }),
    [title, difficulty, description, inputSpec, outputSpec, constraints, samples, tags, timeLimit],
  )

  const languagePayload = useMemo(
    () =>
      Object.entries(languageCodes)
        .map(([language, code]) => {
          const normalizedLanguage = language.trim().toLowerCase()
          if (!normalizedLanguage || !LANGUAGE_VALUE_SET.has(normalizedLanguage)) {
            return null
          }
          if (!code || !code.trim()) {
            return null
          }
          return { language: normalizedLanguage, code }
        })
        .filter((lang): lang is { language: string; code: string } => Boolean(lang)),
    [languageCodes],
  )

  const payload = () => ({
    title,
    difficulty,
    tags,
    timeLimitMinutes: timeLimit,
    description,
    inputSpec,
    outputSpec,
    constraints,
    samples: samples.map((s) => ({ input: s.in, output: s.out })),
    languages: languagePayload,
  })

  const saveDraft = async (asNewVersion: boolean) => {
    if (savingRef.current) return null
    savingRef.current = true
    setSaving(true)
    try {
      let res: Problem
      if (!problemId) {
        res = await workspaceApi.saveProblem(workspaceId, { ...payload(), status: 'draft' })
      } else if (asNewVersion) {
        res = await workspaceApi.createProblemVersion(workspaceId, problemId, payload(), 'draft')
      } else {
        res = await workspaceApi.saveProblem(workspaceId, { id: problemId, status: 'draft', ...payload() })
      }
      if (res?.status) setStatus(res.status as any)
      if (res?.version) setVersion(res.version)
      setBaseline(snapshot)
      return res
    } catch (err: unknown) {
      const msg = err instanceof Error ? err.message : 'Failed to save draft'
      onErrorRef.current?.(msg)
      return null
    } finally {
      setSaving(false)
      savingRef.current = false
    }
  }

  const publish = async (asNewVersion: boolean) => {
    if (publishingRef.current) return null
    if (!hasValidSample) {
      onErrorRef.current?.('Add at least one input/output sample before publishing.')
      return null
    }
    publishingRef.current = true
    setPublishing(true)
    try {
      let res: Problem
      if (!problemId) {
        res = await workspaceApi.saveProblem(workspaceId, { status: 'published', ...payload() })
      } else if (asNewVersion) {
        res = await workspaceApi.createProblemVersion(workspaceId, problemId, payload(), 'published')
      } else {
        res = await workspaceApi.saveProblem(workspaceId, { id: problemId, status: 'published', ...payload() })
      }
      if (res?.status) setStatus(res.status as any)
      if (res?.version) setVersion(res.version)
      setBaseline(snapshot)
      return res
    } catch (err: unknown) {
      const msg = err instanceof Error ? err.message : 'Failed to publish problem'
      onErrorRef.current?.(msg)
      return null
    } finally {
      setPublishing(false)
      publishingRef.current = false
    }
  }

  useEffect(() => {
    if (!problemId) return
    setLoading(true)
    workspaceApi
      .getProblem(workspaceId, problemId)
      .then((problem: Problem) => {
        const loaded = buildSnapshotFromProblem(problem)
        setTitle(loaded.title)
        setStatus((problem.status as any) || 'draft')
        setVersion(problem.version || 1)
        setDifficulty(loaded.difficulty as any)
        setTags(loaded.tags || [])
        setTimeLimit(loaded.timeLimit || 60)
        setDescription(loaded.description || '')
        setInputSpec(loaded.inputSpec || '')
        setOutputSpec(loaded.outputSpec || '')
        setConstraints(loaded.constraints || '')
        setSamples(loaded.samples.length > 0 ? loaded.samples : [{ in: '', out: '' }])
        const codeMap: Record<string, string> = {}
        loaded.languages.forEach((lang) => {
          if (!lang.language || !lang.code) return
          codeMap[lang.language] = lang.code
        })
        setLanguageCodes(codeMap)
        if (loaded.languages.length > 0) {
          setActiveLanguage(loaded.languages[0].language)
        }
        setBaseline(loaded)
      })
      .catch((err: unknown) => {
        const msg = err instanceof Error ? err.message : 'Failed to load problem'
        onErrorRef.current?.(msg)
      })
      .finally(() => setLoading(false))
  }, [problemId, workspaceId])

  return {
    isNew,
    title,
    status,
    version,
    difficulty,
    tags,
    tagInput,
    timeLimit,
    description,
    inputSpec,
    outputSpec,
    constraints,
    samples,
    languageCodes,
    activeLanguage,
    filledLanguages: languagePayload.map((lang) => lang.language).sort(),
    hasValidSample,
    saving,
    publishing,
    loading,
    preview,
    hasChanges,
    setTitle,
    setStatus,
    setVersion,
    setDifficulty,
    setTags,
    setTagInput,
    setTimeLimit,
    setDescription,
    setInputSpec,
    setOutputSpec,
    setConstraints,
    setActiveLanguage,
    setLanguageCode,
    addTag,
    removeTag,
    addSample,
    removeSample,
    updateSample,
    saveDraft,
    publish,
    languageOptions: PROBLEM_LANGUAGE_OPTIONS,
  }
}

export default useProblemEditor
