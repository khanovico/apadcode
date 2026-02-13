import type { CandidateInviteDetails } from '../../apis/panel';

export interface InviteSummary {
  testId: string;
  testName: string;
  candidateEmail: string;
  expectedDurationMinutes: number | null;
}

const normalizeDuration = (value: unknown): number | null => {
  if (typeof value !== 'number' || !Number.isFinite(value)) {
    return null;
  }
  const rounded = Math.round(value);
  return rounded > 0 ? rounded : null;
};

export const toInviteSummary = (invite: CandidateInviteDetails): InviteSummary => {
  const duration = normalizeDuration(invite.expectedDurationMinutes);

  return {
    testId: invite.testId,
    testName: invite.testName,
    candidateEmail: invite.candidateEmail,
    expectedDurationMinutes: duration,
  };
};

export const formatExpectedDuration = (minutes: number | null): string => {
  if (!minutes) {
    return 'Shared at session start';
  }
  if (minutes < 60) {
    return `${minutes} min`;
  }

  const hours = Math.floor(minutes / 60);
  const remaining = minutes % 60;
  if (!remaining) {
    return `${hours}h`;
  }
  return `${hours}h ${remaining}m`;
};
