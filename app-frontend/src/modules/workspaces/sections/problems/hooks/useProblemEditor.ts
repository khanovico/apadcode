import { useEffect, useMemo, useState } from 'react'
import { Problem, workspaceApi } from '../../../api'

type Sample = { in: string; out: string }

type Params = {
  workspaceId: string
  problemId?: string
  onError: (message: string) => void
  onSaved?: (id?: string) => void
}

const useProblemEditor = ({ workspaceId, problemId, onError, onSaved }: Params) => {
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
  const [loading, setLoading] = useState(!isNew)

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

  const save = () => {
    setSaving(true)
    workspaceApi
      .saveProblem(workspaceId, {
        id: problemId,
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
      .then((res: Problem) => {
        if (res?.status) setStatus(res.status as any)
        if (res?.version) setVersion(res.version)
        onSaved?.(res?.id)
      })
      .catch((err: unknown) => {
        const msg = err instanceof Error ? err.message : 'Failed to save problem'
        onError(msg)
      })
      .finally(() => setSaving(false))
  }

  useEffect(() => {
    if (!problemId) return
    setLoading(true)
    workspaceApi
      .getProblem(workspaceId, problemId)
      .then((problem: Problem) => {
        setTitle(problem.title)
        setStatus((problem.status as any) || 'draft')
        setVersion(problem.version || 1)
        setDifficulty(problem.difficulty as any)
        setTags(problem.tags || [])
        setTimeLimit(problem.timeLimitMinutes || 60)
        setDescription(problem.description || '')
        setInputSpec(problem.inputSpec || '')
        setOutputSpec(problem.outputSpec || '')
        setConstraints(problem.constraints || '')
        setSamples((problem.samples || []).map((s) => ({ in: s.input, out: s.output })) || [{ in: '', out: '' }])
      })
      .catch((err: unknown) => {
        const msg = err instanceof Error ? err.message : 'Failed to load problem'
        onError(msg)
      })
      .finally(() => setLoading(false))
  }, [problemId, workspaceId, onError])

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
    loading,
    preview,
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
    save,
  }
}

export default useProblemEditor
