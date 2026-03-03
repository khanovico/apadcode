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
  languages?: ProblemLanguage[];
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

export interface ProblemLanguage {
  language: string;
  code: string;
}

export const getCodeByLanguage = (problem: Problem, language: string = 'python'): string | null => {
  if (!problem.languages || problem.languages.length === 0) {
    return null;
  }
  const match = problem.languages.find((entry) => entry.language === language);
  return match?.code || null;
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

export const updateRoomProblem = async (roomName: string, problemId: string, token: string): Promise<void> => {
  if (!token || !token.trim()) {
    throw new Error('Missing invite token');
  }
  if (!roomName || !roomName.trim()) {
    throw new Error('Missing room name');
  }
  if (!problemId || !problemId.trim()) {
    throw new Error('Missing problem id');
  }
  await apiPost(
    `${API_PREFIX}/room/${roomName}/problem`,
    { problem_id: problemId },
    {
      baseUrl: panelBaseUrl,
      headers: {
        'Content-Type': 'application/json',
        Authorization: `Bearer ${token}`,
      },
    }
  );
};

export interface CandidateInviteDetails {
  inviteId: string;
  testId: string;
  testName: string;
  candidateEmail: string;
  status: string;
  expectedDurationMinutes?: number;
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
  allowInterviewerResults: boolean;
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

export interface EvaluationCriterion {
  id: string;
  name: string;
  description?: string;
  score: number;
  reason: string;
}

export interface EvaluationResponse {
  criteria: EvaluationCriterion[];
  summary: string;
  overall_score: number;
}

export interface EvaluationQueuedResponse {
  status: string;
}

export interface SubmitExperienceFeedbackResponse {
  message: string;
  feedback_id: string;
}

export const submitExperienceFeedback = async (
  token: string,
  stars: number,
  comment?: string
): Promise<SubmitExperienceFeedbackResponse> => {
  if (!token || !token.trim()) {
    throw new Error('Missing invite token');
  }
  if (!Number.isInteger(stars) || stars < 1 || stars > 5) {
    throw new Error('Stars must be between 1 and 5');
  }
  return apiPost<SubmitExperienceFeedbackResponse>(
    `${API_PREFIX}/feedback`,
    {
      stars,
      comment,
    },
    {
      baseUrl: panelBaseUrl,
      headers: {
        'Content-Type': 'application/json',
        Authorization: `Bearer ${token}`,
      },
    }
  );
};

export const evaluateInterview = async (roomName: string, token: string): Promise<EvaluationQueuedResponse> => {
  if (!token || !token.trim()) {
    throw new Error('Missing invite token');
  }
  return apiPost<EvaluationQueuedResponse>(`${API_PREFIX}/evaluate/${roomName}`, {}, {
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
  problem_id: string;
}

export interface RunCodeResponse {
  success: boolean;
  output: string;
  error?: string;
}

export const runCode = async (code: string, language: string, problemId: string, token: string): Promise<RunCodeResponse> => {
  if (!token || !token.trim()) {
    throw new Error('Missing invite token');
  }
  if (!problemId || !problemId.trim()) {
    throw new Error('Missing problem id');
  }
  return apiPost<RunCodeResponse>(`${API_PREFIX}/run`, {
    code,
    language,
    problem_id: problemId,
  }, {
    baseUrl: panelBaseUrl,
    headers: {
      'Content-Type': 'application/json',
      Authorization: `Bearer ${token}`,
    },
  });
};
