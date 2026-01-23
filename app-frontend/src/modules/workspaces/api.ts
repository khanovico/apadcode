import { API_PATHS } from '@consts/apiPaths'
import { apiClient } from '@lib/apiClient'

export type Workspace = {
  id: string
  name: string
  slug: string
  ownerId?: string
  createdAt?: string
  updatedAt?: string
}

export type WorkspaceMembership = {
  workspaceId: string
  workspaceName: string
  workspaceSlug: string
  role: string
}

export type CreateWorkspaceResponse = {
  workspace: Workspace
  role: string
}

export type WorkspaceMember = {
  id: string
  workspaceId: string
  userId: string
  name: string
  email: string
  status: string
  role: string
  joinedAt: number
}

export type PaginatedMembers = {
  items: WorkspaceMember[]
  page: number
  pageSize: number
  total: number
  totalPages: number
}

export type Problem = {
  id: string
  workspaceId: string
  parentId?: string
  status: 'draft' | 'published'
  version: number
  title: string
  difficulty: string
  tags: string[]
  timeLimitMinutes: number
  description: string
  inputSpec: string
  outputSpec: string
  constraints: string
  samples: { input: string; output: string }[]
  updatedAt: number
  createdAt: number
}

export type PaginatedProblems = {
  items: Problem[]
  page: number
  pageSize: number
  total: number
  totalPages: number
}

export type TestTemplate = {
  id: string
  workspaceId: string
  name: string
  description?: string
  tags?: string[]
  track: string
  problemCount: number
  durationMinutes: number
  languages: string[]
  aiVoice?: string
  instructions?: string
  scoringAgenda?: string
  scoringCriteria?: string[]
  allowInterviewerResults?: boolean
  problemLanguages?: Record<string, string[]>
  status: 'draft' | 'active'
  updatedAt: number
  createdAt: number
}

export type PaginatedTests = {
  items: TestTemplate[]
  page: number
  pageSize: number
  total: number
  totalPages: number
}

export type TestSortKey = 'name' | 'updatedAt' | 'problemCount' | 'durationMinutes'

export type TestSavePayload = {
  id?: string
  name: string
  description?: string
  tags?: string[]
  track: string
  durationMinutes: number
  status: TestTemplate['status']
  languages: string[]
  problemCount: number
  aiVoice?: string
  instructions?: string
  scoringAgenda?: string
  scoringCriteria?: string[]
  allowInterviewerResults?: boolean
  problemLanguages?: Record<string, string[]>
}

const stubTestsStore: Record<string, TestTemplate[]> = {}

const buildStubTests = (workspaceId: string): TestTemplate[] => {
  const now = Math.floor(Date.now() / 1000)
  const defaultCriteria = ['correctness', 'code-quality', 'communication', 'problem-solving', 'critical-thinking']
  const defaultProblemLanguages: Record<string, string[]> = {
    'prob-1': ['TypeScript', 'JavaScript'],
    'prob-2': ['TypeScript', 'JavaScript'],
    'prob-3': ['Python', 'Go'],
    'prob-4': ['Go', 'Java'],
  }
  return [
    {
      id: `test-${workspaceId}-01`,
      workspaceId,
      name: 'Frontend Foundations',
      description: 'Foundational UI and state management scenarios.',
      tags: ['ui', 'react', 'state'],
      track: 'Frontend',
      problemCount: 2,
      durationMinutes: 75,
      languages: ['TypeScript', 'JavaScript'],
      aiVoice: 'clarity',
      instructions: 'Focus on tradeoffs and UI accessibility.',
      scoringAgenda: 'balanced',
      scoringCriteria: defaultCriteria,
      allowInterviewerResults: true,
      problemLanguages: {
        'prob-1': defaultProblemLanguages['prob-1'],
        'prob-2': defaultProblemLanguages['prob-2'],
      },
      status: 'active',
      updatedAt: now - 86400 * 2,
      createdAt: now - 86400 * 12,
    },
    {
      id: `test-${workspaceId}-02`,
      workspaceId,
      name: 'Backend Essentials',
      description: 'APIs, data access, and reliability checkpoints.',
      tags: ['api', 'systems'],
      track: 'Backend',
      problemCount: 3,
      durationMinutes: 90,
      languages: ['Go', 'Java'],
      aiVoice: 'focused',
      instructions: 'Probe reasoning and resilience under constraints.',
      scoringAgenda: 'execution',
      scoringCriteria: defaultCriteria,
      allowInterviewerResults: false,
      problemLanguages: {
        'prob-1': defaultProblemLanguages['prob-1'],
        'prob-2': defaultProblemLanguages['prob-2'],
        'prob-3': defaultProblemLanguages['prob-3'],
      },
      status: 'active',
      updatedAt: now - 86400 * 6,
      createdAt: now - 86400 * 20,
    },
    {
      id: `test-${workspaceId}-03`,
      workspaceId,
      name: 'Fullstack Sprint',
      description: 'Cross-stack delivery, integration, and ownership.',
      tags: ['fullstack', 'delivery'],
      track: 'Fullstack',
      problemCount: 4,
      durationMinutes: 120,
      languages: ['TypeScript', 'Python'],
      aiVoice: 'balanced',
      instructions: 'Balance speed with architecture clarity.',
      scoringAgenda: 'product',
      scoringCriteria: defaultCriteria,
      allowInterviewerResults: true,
      problemLanguages: {
        'prob-1': defaultProblemLanguages['prob-1'],
        'prob-2': defaultProblemLanguages['prob-2'],
        'prob-3': defaultProblemLanguages['prob-3'],
        'prob-4': defaultProblemLanguages['prob-4'],
      },
      status: 'draft',
      updatedAt: now - 86400 * 4,
      createdAt: now - 86400 * 9,
    },
    {
      id: `test-${workspaceId}-04`,
      workspaceId,
      name: 'Data Signals',
      description: 'Data-oriented thinking with signal extraction.',
      tags: ['data', 'analysis'],
      track: 'Data',
      problemCount: 2,
      durationMinutes: 60,
      languages: ['Python'],
      aiVoice: 'precise',
      instructions: 'Look for reasoning clarity and validation habits.',
      scoringAgenda: 'analysis',
      scoringCriteria: defaultCriteria,
      allowInterviewerResults: true,
      problemLanguages: {
        'prob-2': defaultProblemLanguages['prob-2'],
        'prob-3': defaultProblemLanguages['prob-3'],
      },
      status: 'active',
      updatedAt: now - 86400 * 1,
      createdAt: now - 86400 * 5,
    },
    {
      id: `test-${workspaceId}-05`,
      workspaceId,
      name: 'API Reliability',
      description: 'Operational maturity and failure-mode thinking.',
      tags: ['reliability', 'api'],
      track: 'Backend',
      problemCount: 3,
      durationMinutes: 80,
      languages: ['Node.js', 'Go'],
      aiVoice: 'calm',
      instructions: 'Emphasize observability and edge cases.',
      scoringAgenda: 'reliability',
      scoringCriteria: defaultCriteria,
      allowInterviewerResults: false,
      problemLanguages: {
        'prob-2': defaultProblemLanguages['prob-2'],
        'prob-3': defaultProblemLanguages['prob-3'],
        'prob-4': defaultProblemLanguages['prob-4'],
      },
      status: 'draft',
      updatedAt: now - 86400 * 9,
      createdAt: now - 86400 * 18,
    },
  ]
}

const getStubTests = (workspaceId: string) => {
  if (!stubTestsStore[workspaceId]) {
    stubTestsStore[workspaceId] = buildStubTests(workspaceId)
  }
  return stubTestsStore[workspaceId]
}

export const workspaceApi = {
  list: () => apiClient.get<WorkspaceMembership[]>(API_PATHS.WORKSPACES),
  create: (payload: { name: string }) => apiClient.post<CreateWorkspaceResponse>(API_PATHS.WORKSPACES, payload),
  members: (
    workspaceId: string,
    page = 1,
    pageSize = 10,
    options?: { search?: string; roles?: string[]; statuses?: string[]; sortBy?: string; sortDir?: 'asc' | 'desc' },
  ) => {
    const params = new URLSearchParams()
    params.set('page', String(page))
    params.set('pageSize', String(pageSize))
    if (options?.search) params.set('q', options.search)
    if (options?.roles?.length) params.set('roles', options.roles.join(','))
    if (options?.statuses?.length) params.set('statuses', options.statuses.join(','))
    if (options?.sortBy) params.set('sort', options.sortBy)
    if (options?.sortDir) params.set('dir', options.sortDir)

    return apiClient.get<PaginatedMembers>(`${API_PATHS.WORKSPACES}/${workspaceId}/members?${params.toString()}`)
  },
  inviteMember: (workspaceId: string, payload: { email: string; role: string; expiresInHours: number }) =>
    apiClient.post(`${API_PATHS.WORKSPACES}/${workspaceId}/invites`, payload),
  listProblems: (
    workspaceId: string,
    page = 1,
    pageSize = 20,
    options?: {
      search?: string
      tags?: string[]
      difficulty?: string[]
      statuses?: string[]
      sortBy?: string
      sortDir?: 'asc' | 'desc'
      latest?: boolean
    },
  ) => {
    const params = new URLSearchParams()
    params.set('page', String(page))
    params.set('pageSize', String(pageSize))
    if (options?.search) params.set('q', options.search)
    if (options?.tags?.length) params.set('tags', options.tags.join(','))
    if (options?.difficulty?.length) params.set('difficulty', options.difficulty.join(','))
    if (options?.statuses?.length) params.set('status', options.statuses.join(','))
    if (options?.sortBy) params.set('sort', options.sortBy)
    if (options?.sortDir) params.set('dir', options.sortDir)
    if (options?.latest) params.set('latest', '1')
    return apiClient.get<PaginatedProblems>(`${API_PATHS.WORKSPACES}/${workspaceId}/problems?${params.toString()}`)
  },
  listTests: (
    workspaceId: string,
    page = 1,
    pageSize = 10,
    options?: {
      search?: string
      tracks?: string[]
      statuses?: string[]
      sortBy?: TestSortKey
      sortDir?: 'asc' | 'desc'
    },
  ) => {
    const all = getStubTests(workspaceId)
    let filtered = [...all]

    if (options?.search) {
      const q = options.search.trim().toLowerCase()
      if (q) {
        filtered = filtered.filter(
          (test) => test.name.toLowerCase().includes(q) || test.track.toLowerCase().includes(q),
        )
      }
    }

    if (options?.tracks?.length) {
      const set = new Set(options.tracks.map((track) => track.toLowerCase()))
      filtered = filtered.filter((test) => set.has(test.track.toLowerCase()))
    }

    if (options?.statuses?.length) {
      const set = new Set(options.statuses.map((status) => status.toLowerCase()))
      filtered = filtered.filter((test) => set.has(test.status.toLowerCase()))
    }

    const sortBy = options?.sortBy || 'updatedAt'
    const dir = options?.sortDir === 'asc' ? 1 : -1
    filtered.sort((a, b) => {
      const aVal = a[sortBy]
      const bVal = b[sortBy]
      if (typeof aVal === 'number' && typeof bVal === 'number') {
        return (aVal - bVal) * dir
      }
      return String(aVal).localeCompare(String(bVal)) * dir
    })

    const total = filtered.length
    const totalPages = Math.max(1, Math.ceil(total / pageSize))
    const start = (page - 1) * pageSize
    const items = filtered.slice(start, start + pageSize)

    return Promise.resolve({
      items,
      page,
      pageSize,
      total,
      totalPages,
    })
  },
  getTest: (workspaceId: string, id: string) => {
    const match = getStubTests(workspaceId).find((test) => test.id === id)
    if (!match) {
      return Promise.reject(new Error('Test not found'))
    }
    return Promise.resolve(match)
  },
  saveTest: (workspaceId: string, payload: TestSavePayload) => {
    const now = Math.floor(Date.now() / 1000)
    const store = getStubTests(workspaceId)
    if (payload.id) {
      const index = store.findIndex((test) => test.id === payload.id)
      if (index === -1) {
        return Promise.reject(new Error('Test not found'))
      }
      const updated = {
        ...store[index],
        name: payload.name,
        description: payload.description,
        tags: payload.tags,
        track: payload.track,
        durationMinutes: payload.durationMinutes,
        languages: payload.languages,
        problemCount: payload.problemCount,
        status: payload.status,
        aiVoice: payload.aiVoice,
        instructions: payload.instructions,
        scoringAgenda: payload.scoringAgenda,
        scoringCriteria: payload.scoringCriteria,
        allowInterviewerResults: payload.allowInterviewerResults,
        problemLanguages: payload.problemLanguages,
        updatedAt: now,
      }
      store[index] = updated
      return Promise.resolve(updated)
    }
    const newTest: TestTemplate = {
      id: `test-${workspaceId}-${now}`,
      workspaceId,
      name: payload.name,
      description: payload.description,
      tags: payload.tags,
      track: payload.track,
      problemCount: payload.problemCount,
      durationMinutes: payload.durationMinutes,
      languages: payload.languages,
      aiVoice: payload.aiVoice,
      instructions: payload.instructions,
      scoringAgenda: payload.scoringAgenda,
      scoringCriteria: payload.scoringCriteria,
      allowInterviewerResults: payload.allowInterviewerResults,
      problemLanguages: payload.problemLanguages,
      status: payload.status,
      updatedAt: now,
      createdAt: now,
    }
    store.unshift(newTest)
    return Promise.resolve(newTest)
  },
  getProblem: (workspaceId: string, id: string) =>
    apiClient.get<Problem>(`${API_PATHS.WORKSPACES}/${workspaceId}/problems/${id}`),
  publishProblem: (workspaceId: string, id: string) =>
    apiClient.put<Problem>(`${API_PATHS.WORKSPACES}/${workspaceId}/problems/${id}/publish`, {}),
  createProblemVersion: (
    workspaceId: string,
    id: string,
    payload: Partial<Problem>,
    status: 'draft' | 'published',
  ) => {
    const body = {
      title: payload.title || '',
      difficulty: payload.difficulty || 'medium',
      tags: payload.tags || [],
      timeLimitMinutes: payload.timeLimitMinutes || 60,
      description: payload.description || '',
      inputSpec: payload.inputSpec || '',
      outputSpec: payload.outputSpec || '',
      constraints: payload.constraints || '',
      samples: payload.samples || [],
    }
    const params = new URLSearchParams({ status })
    return apiClient.post<Problem>(
      `${API_PATHS.WORKSPACES}/${workspaceId}/problems/${id}/versions?${params.toString()}`,
      body,
    )
  },
  saveProblem: (workspaceId: string, payload: Partial<Problem> & { id?: string; status?: 'draft' | 'published' }) => {
    const body = {
      title: payload.title || '',
      difficulty: payload.difficulty || 'medium',
      tags: payload.tags || [],
      timeLimitMinutes: payload.timeLimitMinutes || 60,
      description: payload.description || '',
      inputSpec: payload.inputSpec || '',
      outputSpec: payload.outputSpec || '',
      constraints: payload.constraints || '',
      samples: payload.samples || [],
      ...(payload.status ? { status: payload.status } : {}),
    }
    if (payload.id) {
      return apiClient.put<Problem>(`${API_PATHS.WORKSPACES}/${workspaceId}/problems/${payload.id}`, body)
    }
    return apiClient.post<Problem>(`${API_PATHS.WORKSPACES}/${workspaceId}/problems`, body)
  },
}
