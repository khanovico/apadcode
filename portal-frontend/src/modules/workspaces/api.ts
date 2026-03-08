import { API_PATHS } from '@consts/apiPaths'
import { apiClient } from '@lib/apiClient'

export type Workspace = {
  id: string
  name: string
  slug: string
  logoUrl?: string
  ownerId?: string
  createdAt?: string
  updatedAt?: string
}

export type WorkspaceMembership = {
  workspaceId: string
  workspaceName: string
  workspaceSlug: string
  role: string
  logoUrl?: string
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
  avatarUrl?: string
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

export type WorkspaceMemberRole = 'owner' | 'admin' | 'member' | (string & {})
export type WorkspaceMemberStatus = 'active' | 'invited'
export type MemberRolesResponse = {
  roles: string[]
  assignableRoles: string[]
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
  languages?: ProblemLanguage[]
  description: string
  inputSpec: string
  outputSpec: string
  constraints: string
  samples: { input: string; output: string }[]
  updatedAt: number
  createdAt: number
}

export type ProblemLanguage = {
  language: string
  code: string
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
  problemIds: string[]
  aiVoice?: string
  instructions?: string
  scoringAgenda?: string
  scoringCriteria?: string[]
  allowInterviewerResults?: boolean
  status: 'draft' | 'public'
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

export type TestSortKey = 'name' | 'updatedAt'

export type DeletionGuard = {
  canDelete: boolean
  pendingCandidates: number
  message?: string
}

export type CandidateInviteResultCriterion = {
  id: string
  score?: number
  explanation?: string
  reason?: string
  feedback?: string
  notes?: string
  summary?: string
}

export type CandidateInviteResult = {
  overall_score?: number
  criteria?: CandidateInviteResultCriterion[]
  summary?: string
}

export type CandidateInvite = {
  id: string
  workspaceId: string
  testId: string
  candidateEmail: string
  inviteCode: string
  status: 'queued' | 'pending' | 'sent' | 'in_progress' | 'evaluating' | 'finished' | 'failed' | 'cancelled'
  result?: CandidateInviteResult
  transcript?: string
  createdAt: number
  updatedAt: number
}

export type CandidateInviteProcessToolCall = {
  name: string
  arguments: Record<string, unknown>
}

export type CandidateInviteProcessReasoningLog = {
  reasoning: string
  action: string
}

export type CandidateInviteProcessProblemLog = {
  problemId: string
  logId: string
  speaker?: string
  text?: string
  timeFromBegining?: number
  reasoningLog?: CandidateInviteProcessReasoningLog
  timestampUtc?: string
  reasoning?: string
  action?: string
  toolCalls?: CandidateInviteProcessToolCall[]
}

export type CandidateInviteCriteriaEvaluationLog = {
  criterionKey: string
  referenceLog?: string
  score: number
  reason?: string
}

export type CandidateInviteProcessChatTurn = {
  speaker: string
  text: string
  timestampUtc?: string
}

export type CandidateInviteInterviewProcess = {
  id: string
  workspaceId: string
  testId: string
  candidateEmail: string
  status: CandidateInvite['status'] | string
  problemLogs: CandidateInviteProcessProblemLog[]
  criteriaEvaluations: CandidateInviteCriteriaEvaluationLog[]
  chatHistory: CandidateInviteProcessChatTurn[]
}

export type PaginatedCandidateInvites = {
  items: CandidateInvite[]
  page: number
  pageSize: number
  total: number
  totalPages: number
}

export type DashboardMembersSummary = {
  total: number
  active: number
  invited: number
  owners: number
  admins: number
  members: number
}

export type DashboardProblemsSummary = {
  total: number
  draft: number
  published: number
  easy: number
  medium: number
  hard: number
}

export type DashboardTestsSummary = {
  total: number
  draft: number
  public: number
  withoutProblems: number
  avgProblemsPerTest: number
}

export type DashboardSummary = {
  members: DashboardMembersSummary
  problems: DashboardProblemsSummary
  tests: DashboardTestsSummary
  generatedAt: number
}

export type DashboardTrendBucket = 'hour' | 'day' | 'week' | 'month'
export type DashboardTrendMetric = 'both' | 'invites' | 'interviews'

export type DashboardInviteTrendPoint = {
  bucketKey: string
  bucketStartAt: number
  invitesSent: number
  interviewStarts: number
}

export type DashboardInviteTrend = {
  bucket: DashboardTrendBucket
  metric: DashboardTrendMetric
  range: number
  from: number
  to: number
  points: DashboardInviteTrendPoint[]
  generatedAt: number
}

export type DashboardPipelineStatusCount = {
  status: string
  count: number
}

export type DashboardPipelineSummary = {
  total: number
  queued: number
  pending: number
  sent: number
  inProgress: number
  evaluating: number
  finished: number
  failed: number
  cancelled: number
  active: number
  completionRate: number
  failedRate: number
  breakdown: DashboardPipelineStatusCount[]
}

export type DashboardActionNeeded = {
  draftProblems: number
  draftTests: number
  testsWithoutProblems: number
  pendingInvites: number
  stalledInterviewRuns: number
  stalledEvaluationRuns: number
  total: number
}

export type DashboardTopTest = {
  testId: string
  name: string
  totalInvites: number
  finishedInvites: number
  completionRate: number
  avgScore: number
  lastInviteAt: number
}

export type DashboardInsights = {
  from: number
  to: number
  pipeline: DashboardPipelineSummary
  actionNeeded: DashboardActionNeeded
  topTests: DashboardTopTest[]
  generatedAt: number
}

export type TestSavePayload = {
  id?: string
  name: string
  description?: string
  tags?: string[]
  track: string
  status: TestTemplate['status']
  problemIds: string[]
  aiVoice?: string
  instructions?: string
  scoringAgenda?: string
  scoringCriteria?: string[]
  allowInterviewerResults?: boolean
}

export type TestConfig = {
  id: string
  workspaceId: string
  maxProblemsPerTest: number
  maxCriteriaPerTest: number
  tracks: { id: string; name: string }[]
  aiVoices: { id: string; name: string; url: string }[]
  scoringAgendas: { id: string; agenda: string; description: string }[]
  scoringCriteria: { id: string; name: string; description: string }[]
  updatedAt: number
  createdAt: number
}

export type TestConfigPayload = {
  tracks: { id?: string; name: string }[]
  aiVoices: { id?: string; name: string; url: string }[]
  scoringAgendas: { id?: string; agenda: string; description: string }[]
  scoringCriteria: { id?: string; name: string; description: string }[]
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
  memberRoles: (workspaceId: string) =>
    apiClient.get<MemberRolesResponse>(`${API_PATHS.WORKSPACES}/${workspaceId}/members/roles`),
  updateMemberRole: (workspaceId: string, memberId: string, role: WorkspaceMemberRole) =>
    apiClient.put<void>(`${API_PATHS.WORKSPACES}/${workspaceId}/members/${memberId}/role`, { role }),
  updateMemberStatus: (workspaceId: string, memberId: string, status: WorkspaceMemberStatus) =>
    apiClient.put<void>(`${API_PATHS.WORKSPACES}/${workspaceId}/members/${memberId}/status`, { status }),
  removeMember: (workspaceId: string, memberId: string) =>
    apiClient.delete<void>(`${API_PATHS.WORKSPACES}/${workspaceId}/members/${memberId}`),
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
  getTestConfig: (workspaceId: string) =>
    apiClient.get<TestConfig>(`${API_PATHS.WORKSPACES}/${workspaceId}/test-config`),
  getTestVoicePreview: (workspaceId: string, voiceId: string) =>
    apiClient.getBlob(
      `${API_PATHS.WORKSPACES}/${workspaceId}/test-config/voice-preview?voiceId=${encodeURIComponent(voiceId)}`,
    ),
  updateTestConfig: (workspaceId: string, payload: TestConfigPayload) =>
    apiClient.put<TestConfig>(`${API_PATHS.WORKSPACES}/${workspaceId}/test-config`, payload),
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
    const params = new URLSearchParams()
    params.set('page', String(page))
    params.set('pageSize', String(pageSize))
    if (options?.search) params.set('q', options.search)
    if (options?.tracks?.length) params.set('track', options.tracks.join(','))
    if (options?.statuses?.length) params.set('status', options.statuses.join(','))
    if (options?.sortBy) params.set('sort', options.sortBy)
    if (options?.sortDir) params.set('dir', options.sortDir)

    return apiClient.get<PaginatedTests>(`${API_PATHS.WORKSPACES}/${workspaceId}/tests?${params.toString()}`)
  },
  getTest: (workspaceId: string, id: string) =>
    apiClient.get<TestTemplate>(`${API_PATHS.WORKSPACES}/${workspaceId}/tests/${id}`),
  saveTest: (workspaceId: string, payload: TestSavePayload) => {
    if (payload.id) {
      return apiClient.put<TestTemplate>(
        `${API_PATHS.WORKSPACES}/${workspaceId}/tests/${payload.id}`,
        payload,
      )
    }
    return apiClient.post<TestTemplate>(`${API_PATHS.WORKSPACES}/${workspaceId}/tests`, payload)
  },
  deleteTest: (workspaceId: string, id: string) =>
    apiClient.delete<void>(`${API_PATHS.WORKSPACES}/${workspaceId}/tests/${id}`),
  getTestDeleteGuard: (workspaceId: string, id: string) =>
    apiClient.get<DeletionGuard>(`${API_PATHS.WORKSPACES}/${workspaceId}/tests/${id}/delete-check`),
  createCandidateInvites: (workspaceId: string, testId: string, emails: string[]) =>
    apiClient.post<{ invites: CandidateInvite[]; created: number; failed: number }>(
      `${API_PATHS.WORKSPACES}/${workspaceId}/tests/${testId}/invites`,
      { emails },
    ),
  listCandidateInvites: (
    workspaceId: string,
    testId: string,
    page: number,
    pageSize: number,
    options?: {
      statuses?: string[]
      sortBy?: string
      sortDir?: 'asc' | 'desc'
    },
  ) => {
    const params = new URLSearchParams({
      page: page.toString(),
      pageSize: pageSize.toString(),
    })
    if (options?.statuses && options.statuses.length > 0) {
      params.append('statuses', options.statuses.join(','))
    }
    if (options?.sortBy) {
      params.append('sort', options.sortBy)
    }
    if (options?.sortDir) {
      params.append('dir', options.sortDir)
    }
    return apiClient.get<PaginatedCandidateInvites>(
      `${API_PATHS.WORKSPACES}/${workspaceId}/tests/${testId}/invites?${params.toString()}`,
    )
  },
  cancelCandidateInvite: (workspaceId: string, testId: string, inviteId: string) =>
    apiClient.post<CandidateInvite>(`${API_PATHS.WORKSPACES}/${workspaceId}/tests/${testId}/invites/${inviteId}/cancel`, {}),
  getCandidateInviteInterviewProcess: (workspaceId: string, testId: string, inviteId: string) =>
    apiClient.get<CandidateInviteInterviewProcess>(
      `${API_PATHS.WORKSPACES}/${workspaceId}/tests/${testId}/invites/${inviteId}/process`,
    ),
  getProblem: (workspaceId: string, id: string) =>
    apiClient.get<Problem>(`${API_PATHS.WORKSPACES}/${workspaceId}/problems/${id}`),
  deleteProblem: (workspaceId: string, id: string) =>
    apiClient.delete<void>(`${API_PATHS.WORKSPACES}/${workspaceId}/problems/${id}`),
  getProblemDeleteGuard: (workspaceId: string, id: string) =>
    apiClient.get<DeletionGuard>(`${API_PATHS.WORKSPACES}/${workspaceId}/problems/${id}/delete-check`),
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
      languages: payload.languages || [],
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
      languages: payload.languages || [],
      ...(payload.status ? { status: payload.status } : {}),
    }
    if (payload.id) {
      return apiClient.put<Problem>(`${API_PATHS.WORKSPACES}/${workspaceId}/problems/${payload.id}`, body)
    }
    return apiClient.post<Problem>(`${API_PATHS.WORKSPACES}/${workspaceId}/problems`, body)
  },
  getWorkspace: (workspaceId: string) => apiClient.get<Workspace>(`${API_PATHS.WORKSPACES}/${workspaceId}`),
  getWorkspaceLogoUrl: async (workspaceId: string) => {
    const url = await apiClient.get<string>(`${API_PATHS.WORKSPACES}/${workspaceId}/logo`)
    return { url }
  },
  updateWorkspace: (workspaceId: string, payload: { name?: string; slug?: string; logoUrl?: string }) =>
    apiClient.put<Workspace>(`${API_PATHS.WORKSPACES}/${workspaceId}`, payload),
  uploadWorkspaceLogo: (workspaceId: string, file: File) => {
    const formData = new FormData()
    formData.append('file', file)
    return apiClient.post<{ url: string; key: string }>(`${API_PATHS.WORKSPACES}/${workspaceId}/logo`, formData)
  },
  deleteWorkspaceLogo: (workspaceId: string) =>
    apiClient.delete<{ message: string }>(`${API_PATHS.WORKSPACES}/${workspaceId}/logo`),
  updateUser: (payload: { name?: string; avatarUrl?: string; password?: string }) =>
    apiClient.put<any>(`${API_PATHS.AUTH}/me`, payload),
  getUserAvatarUrl: async () => {
    const url = await apiClient.get<string>(`${API_PATHS.AUTH}/me/avatar`)
    return { url }
  },
  uploadUserAvatar: (file: File) => {
    const formData = new FormData()
    formData.append('file', file)
    return apiClient.post<{ url: string; key: string }>(`${API_PATHS.AUTH}/me/avatar`, formData)
  },
  deleteUserAvatar: () => apiClient.delete<{ message: string }>(`${API_PATHS.AUTH}/me/avatar`),
  getDashboardSummary: (workspaceId: string) =>
    apiClient.get<DashboardSummary>(`${API_PATHS.WORKSPACES}/${workspaceId}/dashboard/summary`),
  getDashboardInviteTrend: (
    workspaceId: string,
    bucket: DashboardTrendBucket = 'day',
    range?: number,
    metric: DashboardTrendMetric = 'both',
  ) => {
    const params = new URLSearchParams({ bucket })
    params.set('metric', metric)
    if (range && range > 0) {
      params.set('range', String(range))
    }
    return apiClient.get<DashboardInviteTrend>(
      `${API_PATHS.WORKSPACES}/${workspaceId}/dashboard/invite-trend?${params.toString()}`,
    )
  },
  getDashboardInsights: (workspaceId: string, rangeDays = 30) => {
    const params = new URLSearchParams({ rangeDays: String(rangeDays) })
    return apiClient.get<DashboardInsights>(
      `${API_PATHS.WORKSPACES}/${workspaceId}/dashboard/insights?${params.toString()}`,
    )
  },
}
