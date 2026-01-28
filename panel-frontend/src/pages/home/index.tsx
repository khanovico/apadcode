import { useEffect, useState } from 'react';
import { useNavigate, useParams } from 'react-router-dom';
import { getCandidateInvite, getCandidateInviteTest, joinCandidateInvite, joinSession } from '../../apis/panel';
import { useMediaPermissions } from '../../hooks';
import { InviteError, PermissionStatus } from '../../components';
import { INVITE_TOKEN_KEY } from '../../constants/storage';

export const HomePage = () => {
  const navigate = useNavigate();
  const { inviteCode } = useParams();
  const [isLoading, setIsLoading] = useState(false);
  const [inviteLoading, setInviteLoading] = useState(false);
  const [invite, setInvite] = useState<{
    testName: string;
    testId: string;
    candidateEmail: string;
  } | null>(null);
  const [candidateName, setCandidateName] = useState('');
  const [error, setError] = useState<string | null>(null);
  const { permissions, allGranted, requestPermissions } = useMediaPermissions();

  const handleRequestPermissions = async () => {
    await requestPermissions();
  };

  useEffect(() => {
    setError(null);
    setInvite(null);
    sessionStorage.removeItem(INVITE_TOKEN_KEY);

    if (!inviteCode) {
      return;
    }

    setInviteLoading(true);
    getCandidateInvite(inviteCode)
      .then((data) => {
        setInvite({
          testId: data.testId,
          testName: data.testName,
          candidateEmail: data.candidateEmail,
        });
      })
      .catch((err) => {
        const msg = err instanceof Error ? err.message : 'Failed to load invite';
        setError(msg);
      })
      .finally(() => setInviteLoading(false));
  }, [inviteCode]);

  const handleJoin = async () => {
    if (!allGranted) {
      setError('Please allow microphone and speaker access to join the session');
      return;
    }
    if (!inviteCode) {
      setError('Invite code is missing');
      return;
    }
    if (!candidateName.trim()) {
      setError('Please enter your name to continue');
      return;
    }

    setIsLoading(true);
    setError(null);
    try {
      const joinInvite = await joinCandidateInvite(inviteCode, candidateName.trim());
      if (!joinInvite.token) {
        throw new Error('Invite token missing from server response');
      }
      sessionStorage.setItem(INVITE_TOKEN_KEY, joinInvite.token);
      const testInfo = await getCandidateInviteTest(joinInvite.token);
      const firstProblemId = testInfo.problems[0]?.id;
      if (!firstProblemId) {
        throw new Error('No problems available for this test');
      }
      const livekit = await joinSession(firstProblemId, joinInvite.token);
      navigate('/panel', {
        state: {
          inviteToken: joinInvite.token,
          testName: testInfo.testName,
          allowInterviewerResults: testInfo.allowInterviewerResults ?? true,
          problemSummaries: testInfo.problems,
          selectedProblemId: firstProblemId,
          livekit,
        },
      });
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Failed to join session');
      console.error('Failed to join session:', err);
    } finally {
      setIsLoading(false);
    }
  };

  if (!inviteCode) {
    return (
      <InviteError
        message="This page requires a valid invite link. Please open the link you received."
      />
    );
  }

  if (!inviteLoading && !invite) {
    return (
      <InviteError
        message={error || 'Invite not found.'}
      />
    );
  }

  return (
    <div className="h-screen w-screen flex items-center justify-center bg-gray-900">
      <div className="text-center space-y-8 max-w-lg w-full px-6">
        <h1 className="text-5xl font-bold text-white mb-2">APADCode</h1>
        <p className="text-lg text-gray-400 mb-6">Join your interview session</p>

        {inviteLoading ? (
          <p className="text-sm text-gray-500">Loading invite details...</p>
        ) : (
          <div className="bg-gray-800/60 border border-gray-700 rounded-xl p-6 text-left space-y-4">
            <div>
              <p className="text-xs uppercase tracking-wide text-gray-400">Test</p>
              <p className="text-lg font-semibold text-white">{invite?.testName}</p>
            </div>
            <div>
              <p className="text-xs uppercase tracking-wide text-gray-400">Candidate email</p>
              <p className="text-base text-gray-200">{invite?.candidateEmail}</p>
            </div>
            <div>
              <label className="block text-xs uppercase tracking-wide text-gray-400 mb-2" htmlFor="candidateName">
                Your name
              </label>
              <input
                id="candidateName"
                type="text"
                value={candidateName}
                onChange={(event) => setCandidateName(event.target.value)}
                placeholder="Enter your full name"
                className="w-full rounded-lg bg-gray-900 border border-gray-700 px-4 py-3 text-white placeholder-gray-500 focus:outline-none focus:ring-2 focus:ring-blue-500"
              />
            </div>
          </div>
        )}

        <div className="flex items-center gap-3 mb-2 justify-center">
          <PermissionStatus
            type="microphone"
            status={permissions.microphone}
            onRequest={handleRequestPermissions}
          />
          <PermissionStatus
            type="speaker"
            status={permissions.speaker}
            onRequest={handleRequestPermissions}
          />
        </div>

        {error && (
          <div className="text-red-400 text-sm">{error}</div>
        )}

        {!allGranted && (
          <p className="text-sm text-gray-500">
            Please allow microphone and speaker access to continue
          </p>
        )}

        <button
          onClick={handleJoin}
          disabled={isLoading || !allGranted || !invite || inviteLoading}
          className="px-8 py-4 bg-blue-600 hover:bg-blue-700 disabled:bg-gray-600 disabled:cursor-not-allowed text-white rounded-lg text-lg font-semibold transition-colors shadow-lg hover:shadow-xl w-50"
        >
          {isLoading ? 'Joining...' : 'Join'}
        </button>
      </div>
    </div>
  );
};
