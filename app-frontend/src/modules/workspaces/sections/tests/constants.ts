export type SelectOption = {
  label: string
  value: string
}

export type ProblemOption = {
  id: string
  title: string
  difficulty: string
  timeLimitMinutes: number
}

export type ProblemSettings = Record<string, { languages: string[] }>

export type ScoringCriterionOption = {
  value: string
  label: string
  description: string
}

export const TRACK_OPTIONS: SelectOption[] = [
  { label: 'Frontend', value: 'Frontend' },
  { label: 'Backend', value: 'Backend' },
  { label: 'Fullstack', value: 'Fullstack' },
  { label: 'Data', value: 'Data' },
]

export const AI_VOICE_OPTIONS: SelectOption[] = [
  { label: 'Calm', value: 'calm' },
  { label: 'Clarity', value: 'clarity' },
  { label: 'Focused', value: 'focused' },
  { label: 'Balanced', value: 'balanced' },
  { label: 'Precise', value: 'precise' },
]

export const SCORING_AGENDAS: Array<SelectOption & { description: string }> = [
  {
    label: 'Balanced evaluation',
    value: 'balanced',
    description: 'Broad signal across correctness, quality, and communication.',
  },
  {
    label: 'Execution speed',
    value: 'execution',
    description: 'Emphasize delivery pace and correctness under time pressure.',
  },
  {
    label: 'Product thinking',
    value: 'product',
    description: 'Prioritize user impact, tradeoffs, and scope awareness.',
  },
  {
    label: 'Systems reliability',
    value: 'reliability',
    description: 'Focus on resilience, observability, and failure modes.',
  },
  {
    label: 'Analytical depth',
    value: 'analysis',
    description: 'Reward hypothesis, validation, and reasoning clarity.',
  },
]

export const SCORING_AGENDA_OPTIONS: SelectOption[] = SCORING_AGENDAS.map(({ label, value }) => ({ label, value }))

export const SCORING_CRITERIA: ScoringCriterionOption[] = [
  {
    value: 'correctness',
    label: 'Code correctness',
    description: 'Does the solution work and pass expected cases?',
  },
  {
    value: 'code-quality',
    label: 'Code quality',
    description: 'Readability, structure, and maintainability.',
  },
  {
    value: 'communication',
    label: 'Communication',
    description: 'Clarity when explaining tradeoffs and steps.',
  },
  {
    value: 'problem-solving',
    label: 'Problem solving',
    description: 'Approach selection and reasoning under constraints.',
  },
  {
    value: 'critical-thinking',
    label: 'Critical thinking',
    description: 'Edge case awareness and validation habits.',
  },
  {
    value: 'efficiency',
    label: 'Efficiency',
    description: 'Time and space complexity awareness.',
  },
  {
    value: 'testing',
    label: 'Testing discipline',
    description: 'Use of tests or validation strategies.',
  },
  {
    value: 'system-design',
    label: 'System design',
    description: 'Architecture choices and scalability thinking.',
  },
  {
    value: 'debugging',
    label: 'Debugging',
    description: 'Ability to diagnose issues quickly.',
  },
  {
    value: 'edge-cases',
    label: 'Edge cases',
    description: 'Coverage of tricky inputs and constraints.',
  },
  {
    value: 'tradeoffs',
    label: 'Tradeoff analysis',
    description: 'Weighing options with clear reasoning.',
  },
]

export const DEFAULT_SCORING_CRITERIA = SCORING_CRITERIA.slice(0, 5).map((criterion) => criterion.value)

export const LANGUAGE_OPTIONS = ['TypeScript', 'JavaScript', 'Node.js', 'Python', 'Go', 'Java']

export const DEFAULT_PROBLEM_LANGUAGES = [...LANGUAGE_OPTIONS]

export const PROBLEM_LIBRARY: ProblemOption[] = [
  { id: 'prob-1', title: 'Two Sum', difficulty: 'Easy', timeLimitMinutes: 30 },
  { id: 'prob-2', title: 'Longest Substring', difficulty: 'Medium', timeLimitMinutes: 40 },
  { id: 'prob-3', title: 'K-Closest Points', difficulty: 'Medium', timeLimitMinutes: 45 },
  { id: 'prob-4', title: 'Service Rate Limiter', difficulty: 'Hard', timeLimitMinutes: 60 },
]
