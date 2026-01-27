import { apiGet, apiPost, apiDelete, getPanelApiBaseUrl, getPortalApiBaseUrl } from '../utils/api';

export interface Problem {
  id: string;
  title: string;
  description: string;
  difficulty: string;
  timeLimitMinutes: number;
  inputSpec: string;
  outputSpec: string;
  constraints: string;
  tags?: string[];
  samples: Array<{
    input: string;
    output: string;
  }>;
}

export interface ProblemResponse {
  problem: Problem;
}

export interface JoinResponse {
  room_name: string;
  token: string;
  url: string;
}

const API_PREFIX = '/api/v1/panel';
const CANDIDATE_INVITES_PREFIX = '/api/v1/candidate-invites';
const panelBaseUrl = getPanelApiBaseUrl();
const portalBaseUrl = getPortalApiBaseUrl();

export const fetchRandomProblem = async (language?: string): Promise<Problem> => {
  const data = await apiGet<ProblemResponse>(
    `${API_PREFIX}/problem/random`,
    language ? { language } : undefined,
    { baseUrl: panelBaseUrl }
  );
  return data.problem;
};

export const getCodeByLanguage = (_problem: Problem, _language: string = 'python'): string | null => {
  return '';
};

export const joinSession = async (problemId: string, token: string): Promise<JoinResponse> => {
  if (!token || !token.trim()) {
    throw new Error('Missing invite token');
  }
  return apiPost<JoinResponse>(`${API_PREFIX}/join`, { problem_id: problemId }, {
    baseUrl: panelBaseUrl,
    headers: {
      'Content-Type': 'application/json',
      Authorization: `Bearer ${token}`,
    },
  });
};

export interface CandidateInviteDetails {
  inviteId: string;
  testId: string;
  testName: string;
  candidateEmail: string;
  status: string;
}

export interface CandidateInviteJoinResponse {
  token: string;
  inviteId: string;
  testId: string;
  testName: string;
  candidateEmail: string;
  candidateName: string;
}

export interface CandidateInviteSession {
  inviteId: string;
  testId: string;
  testName: string;
  candidateEmail: string;
  candidateName: string;
}

export interface CandidateInviteTestProblem {
  id: string;
  title: string;
  difficulty: string;
  timeLimitMinutes: number;
}

export interface CandidateInviteTestResponse {
  testId: string;
  testName: string;
  problems: CandidateInviteTestProblem[];
}

export const getCandidateInvite = async (inviteCode: string): Promise<CandidateInviteDetails> => {
  return apiGet<CandidateInviteDetails>(`${CANDIDATE_INVITES_PREFIX}/${inviteCode}`, undefined, { baseUrl: portalBaseUrl });
};

export const joinCandidateInvite = async (inviteCode: string, name: string): Promise<CandidateInviteJoinResponse> => {
  return apiPost<CandidateInviteJoinResponse>(`${CANDIDATE_INVITES_PREFIX}/${inviteCode}/join`, { name }, { baseUrl: portalBaseUrl });
};

export const getCandidateInviteSession = async (token: string): Promise<CandidateInviteSession> => {
  if (!token || !token.trim()) {
    throw new Error('Missing invite token');
  }
  return apiGet<CandidateInviteSession>(
    `${CANDIDATE_INVITES_PREFIX}/session`,
    undefined,
    {
      baseUrl: portalBaseUrl,
      headers: {
        'Content-Type': 'application/json',
        Authorization: `Bearer ${token}`,
      },
    }
  );
};

export const getCandidateInviteTest = async (token: string): Promise<CandidateInviteTestResponse> => {
  if (!token || !token.trim()) {
    throw new Error('Missing invite token');
  }
  return apiGet<CandidateInviteTestResponse>(
    `${CANDIDATE_INVITES_PREFIX}/session/test`,
    undefined,
    {
      baseUrl: portalBaseUrl,
      headers: {
        'Content-Type': 'application/json',
        Authorization: `Bearer ${token}`,
      },
    }
  );
};

export const getCandidateInviteProblem = async (token: string, problemId: string): Promise<Problem> => {
  if (!token || !token.trim()) {
    throw new Error('Missing invite token');
  }
  return apiGet<Problem>(
    `${CANDIDATE_INVITES_PREFIX}/session/problems/${problemId}`,
    undefined,
    {
      baseUrl: portalBaseUrl,
      headers: {
        'Content-Type': 'application/json',
        Authorization: `Bearer ${token}`,
      },
    }
  );
};

export const deleteRoom = async (roomName: string, token: string): Promise<void> => {
  if (!token || !token.trim()) {
    throw new Error('Missing invite token');
  }
  await apiDelete(`${API_PREFIX}/room/${roomName}`, {
    baseUrl: panelBaseUrl,
    headers: {
      'Content-Type': 'application/json',
      Authorization: `Bearer ${token}`,
    },
  });
};

export interface EvaluationMetrics {
  problem_understanding: number;
  code_quality: number;
  communication: number;
  problem_solving: number;
  technical_knowledge: number;
  problem_understanding_reason?: string;
  code_quality_reason?: string;
  communication_reason?: string;
  problem_solving_reason?: string;
  technical_knowledge_reason?: string;
}

export interface EvaluationResponse {
  metrics: EvaluationMetrics;
  summary: string;
}

export const evaluateInterview = async (roomName: string, token: string): Promise<EvaluationResponse> => {
  if (!token || !token.trim()) {
    throw new Error('Missing invite token');
  }
  return apiPost<EvaluationResponse>(`${API_PREFIX}/evaluate/${roomName}`, {}, {
    baseUrl: panelBaseUrl,
    headers: {
      'Content-Type': 'application/json',
      Authorization: `Bearer ${token}`,
    },
  });
};

export interface RunCodeRequest {
  code: string;
  language: string;
}

export interface RunCodeResponse {
  success: boolean;
  output: string;
  error?: string;
}

export const runCode = async (code: string, language: string, token: string): Promise<RunCodeResponse> => {
  if (!token || !token.trim()) {
    throw new Error('Missing invite token');
  }
  return apiPost<RunCodeResponse>(`${API_PREFIX}/run`, {
    code,
    language,
  }, {
    baseUrl: panelBaseUrl,
    headers: {
      'Content-Type': 'application/json',
      Authorization: `Bearer ${token}`,
    },
  });
};
