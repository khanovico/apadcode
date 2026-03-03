import type { InviteSummary } from './invite-utils';
import { formatExpectedDuration } from './invite-utils';

interface HomeSessionPanelProps {
  invite: InviteSummary | null;
  inviteLoading: boolean;
  candidateName: string;
  onCandidateNameChange: (nextName: string) => void;
  allGranted: boolean;
  cameraReady: boolean;
  isNoisyEnvironment: boolean;
  error: string | null;
  isLoading: boolean;
  onJoin: () => void;
  onDecline: () => void;
}

export const HomeSessionPanel = ({
  invite,
  inviteLoading,
  candidateName,
  onCandidateNameChange,
  allGranted,
  cameraReady,
  isNoisyEnvironment,
  error,
  isLoading,
  onJoin,
  onDecline,
}: HomeSessionPanelProps) => {
  const joinDisabled =
    isLoading ||
    inviteLoading ||
    !invite ||
    !allGranted ||
    !cameraReady ||
    isNoisyEnvironment ||
    !candidateName.trim();
  const durationLabel = formatExpectedDuration(invite?.expectedDurationMinutes ?? null);

  return (
    <section className="self-start rounded-2xl border border-gray-800 bg-gray-900/80 p-4 shadow-xl sm:p-5">
      <div className="flex flex-col gap-4">
        <div className="space-y-2 rounded-xl border border-amber-600/40 bg-amber-950/30 p-3">
          <p className="text-xs font-semibold uppercase tracking-[0.14em] text-amber-300">Caution</p>
          <ul className="list-disc space-y-1 pl-4 text-xs text-amber-100/90">
            <li>AI-assisted cheating or external help is prohibited.</li>
            <li>Turning off, hiding, or blocking your camera is not allowed.</li>
            <li>Copy and paste from third-party sources is not allowed.</li>
            <li>Do not refresh the browser during the interview.</li>
            <li>Do not join the interview from multiple sessions or devices.</li>
            <li>Stay in a quiet place and minimize background noise during the interview.</li>
          </ul>
        </div>

        <div className="space-y-1">
          <p className="text-sm font-semibold uppercase tracking-[0.18em] text-gray-300">Session details</p>
          <h2 className="text-xl font-semibold text-white">Join interview</h2>
          <p className="text-xs text-gray-400">Review details and join when your setup is ready.</p>
        </div>

        {inviteLoading ? (
          <div className="rounded-xl border border-gray-800 bg-gray-950 p-3 text-sm text-gray-400">
            Loading invite details...
          </div>
        ) : (
          <div className="space-y-2 rounded-xl border border-gray-800 bg-gray-950 p-3">
            <div className="flex items-start justify-between gap-6">
              <span className="text-xs uppercase tracking-wide text-gray-400">Test</span>
              <span className="text-right text-sm font-medium text-gray-100">{invite?.testName || '-'}</span>
            </div>
            <div className="flex items-start justify-between gap-6">
              <span className="text-xs uppercase tracking-wide text-gray-400">Candidate email</span>
              <span className="text-right text-sm font-medium text-gray-100">{invite?.candidateEmail || '-'}</span>
            </div>
            <div className="flex items-start justify-between gap-6">
              <span className="text-xs uppercase tracking-wide text-gray-400">Expected duration</span>
              <span className="text-right text-sm font-medium text-gray-100">{durationLabel}</span>
            </div>
          </div>
        )}

        <label className="block space-y-2">
          <span className="text-xs font-semibold uppercase tracking-wide text-gray-400">Your name</span>
          <input
            type="text"
            value={candidateName}
            onChange={(event) => onCandidateNameChange(event.target.value)}
            placeholder="Enter your full name"
            className="w-full rounded-lg border border-gray-700 bg-gray-950 px-4 py-3 text-sm text-gray-100 placeholder-gray-500 focus:outline-none focus:ring-2 focus:ring-blue-500"
          />
        </label>

        {!allGranted || !cameraReady ? (
          <p className="text-xs text-amber-300">Allow camera, microphone, and speaker access and ensure camera preview is active.</p>
        ) : null}
        {isNoisyEnvironment ? (
          <p className="text-xs text-red-400">High background noise detected. Move to a quieter place before joining.</p>
        ) : null}
        {error ? <p className="text-xs text-red-400">{error}</p> : null}

        <div className="flex items-center gap-3">
          <button
            type="button"
            onClick={onJoin}
            disabled={joinDisabled}
            className="flex-1 rounded-lg bg-blue-600 px-4 py-3 text-sm font-semibold text-white transition-colors hover:bg-blue-500 disabled:cursor-not-allowed disabled:bg-gray-700 disabled:text-gray-400"
          >
            {isLoading ? 'Joining...' : 'Join now'}
          </button>
          <button
            type="button"
            onClick={onDecline}
            className="rounded-lg border border-gray-700 px-4 py-3 text-sm font-semibold text-gray-200 transition-colors hover:bg-gray-800"
          >
            Decline
          </button>
        </div>
      </div>
    </section>
  );
};
