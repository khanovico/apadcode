import { apiGet, apiPost, apiDelete } from '../utils/api';

export interface Problem {
  id: string;
  title: string;
  description: string;
  difficulty: string;
  constraints: string;
  examples: Array<{
    input: string;
    output: string;
    explanation?: string;
  }>;
  languages: Array<{
    language: string;
    code: string;
    test_cases: Array<{
      input: string;
      expected: string;
    }>;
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

const API_PREFIX = '/api/v1/panel-test';

export const fetchRandomProblem = async (language?: string): Promise<Problem> => {
  const data = await apiGet<ProblemResponse>(
    `${API_PREFIX}/problem/random`,
    language ? { language } : undefined
  );
  return data.problem;
};

export const fetchProblem = async (id: string, language?: string): Promise<Problem> => {
  const data = await apiGet<ProblemResponse>(
    `${API_PREFIX}/problem/${id}`,
    language ? { language } : undefined
  );
  return data.problem;
};

export const getCodeByLanguage = (problem: Problem, language: string = 'python'): string | null => {
  const langData = problem.languages.find(lang => lang.language === language);
  return langData?.code || null;
};

export const joinSession = async (problemId: string): Promise<JoinResponse> => {
  return apiPost<JoinResponse>(`${API_PREFIX}/join`, { problem_id: problemId });
};

export const deleteRoom = async (roomName: string): Promise<void> => {
  await apiDelete(`${API_PREFIX}/room/${roomName}`);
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

export const evaluateInterview = async (roomName: string): Promise<EvaluationResponse> => {
  return apiPost<EvaluationResponse>(`${API_PREFIX}/evaluate/${roomName}`, {});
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

export const runCode = async (code: string, language: string): Promise<RunCodeResponse> => {
  return apiPost<RunCodeResponse>(`${API_PREFIX}/run`, {
    code,
    language,
  });
};

