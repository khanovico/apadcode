import { useEffect, useMemo, useRef, useState } from 'react'
import { Problem, workspaceApi } from '@modules/workspaces/api'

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
}

const buildSnapshotFromProblem = (problem: Problem): Snapshot => {
  const mappedSamples = (problem.samples || []).map((s) => ({ in: s.input, out: s.output }))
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
    }),
    [title, difficulty, tags, timeLimit, description, inputSpec, outputSpec, constraints, samples],
  )

  const hasChanges = useMemo(() => {
    if (!baseline) return false
    return JSON.stringify(snapshot) !== JSON.stringify(baseline)
  }, [snapshot, baseline])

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
    addTag,
    removeTag,
    addSample,
    removeSample,
    updateSample,
    saveDraft,
    publish,
  }
}

export default useProblemEditor
