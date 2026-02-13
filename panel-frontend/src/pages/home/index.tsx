import { useEffect, useState } from 'react';
import { useNavigate, useParams } from 'react-router-dom';
import { getCandidateInvite, getCandidateInviteTest, joinCandidateInvite, joinSession } from '../../apis/panel';
import { useMediaPermissions } from '../../hooks';
import { InviteError, Logo } from '../../components';
import { INVITE_TOKEN_KEY } from '../../constants/storage';
import { HomeAccessPanel } from './home-access-panel';
import { HomeSessionPanel } from './home-session-panel';
import { type InviteSummary, toInviteSummary } from './invite-utils';
import { NoInviteState } from './no-invite-state';
import { usePrejoinMedia } from './use-prejoin-media';

export const HomePage = () => {
  const navigate = useNavigate();
  const { inviteCode } = useParams();
  const [isLoading, setIsLoading] = useState(false);
  const [inviteLoading, setInviteLoading] = useState(false);
  const [invite, setInvite] = useState<InviteSummary | null>(null);
  const [candidateName, setCandidateName] = useState('');
  const [error, setError] = useState<string | null>(null);
  const { permissions, allGranted, requestPermissions } = useMediaPermissions();
  const {
    videoRef,
    cameraStatus,
    cameraError,
    hasCameraPreview,
    cameras,
    microphones,
    speakers,
    microphoneLevel,
    isNoisyEnvironment,
    selectedCameraId,
    selectedMicrophoneId,
    selectedSpeakerId,
    selectMicrophone,
    setSelectedSpeakerId,
    selectCamera,
    requestCameraAccess,
    startMicrophoneMeter,
    stopMicrophoneMeter,
    refreshDevices,
  } = usePrejoinMedia();
  const isCameraReady =
    cameraStatus === 'granted' &&
    hasCameraPreview &&
    cameras.length > 0 &&
    !cameraError;

  const handleRequestPermissions = async () => {
    const nextPermissions = await requestPermissions();
    if (nextPermissions.microphone === 'denied') {
      setError('Microphone access is blocked. Allow it in browser site settings and retry.');
      stopMicrophoneMeter();
    } else {
      setError(null);
      if (nextPermissions.microphone === 'granted') {
        await startMicrophoneMeter();
      }
    }
    await refreshDevices();
  };

  const handleRequestCamera = async () => {
    await requestCameraAccess();
  };

  const handleDecline = () => {
    sessionStorage.removeItem(INVITE_TOKEN_KEY);
    navigate('/');
  };

  useEffect(() => {
    if (permissions.microphone === 'granted') {
      void refreshDevices();
      void startMicrophoneMeter();
      return;
    }
    stopMicrophoneMeter();
  }, [permissions.microphone, refreshDevices, startMicrophoneMeter, stopMicrophoneMeter]);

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
        setInvite(toInviteSummary(data));
      })
      .catch((err) => {
        const msg = err instanceof Error ? err.message : 'Failed to load invite';
        setError(msg);
      })
      .finally(() => setInviteLoading(false));
  }, [inviteCode]);

  const handleJoin = async () => {
    if (!allGranted || !isCameraReady) {
      setError('Please allow camera, microphone, and speaker access to join the session');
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
    if (isNoisyEnvironment) {
      setError('Background noise is too high. Please move to a quieter place.');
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
    return <NoInviteState />;
  }

  if (!inviteLoading && !invite) {
    return (
      <InviteError
        message={error || 'Invite not found.'}
      />
    );
  }

  return (
    <div className="h-screen w-full overflow-hidden bg-gray-950">
      <div className="mx-auto flex h-full w-full max-w-7xl flex-col px-4 py-4 sm:px-6 sm:py-5">
        <div className="mb-3 space-y-1">
          <h1 className="flex items-center gap-2">
            <Logo className="text-2xl sm:text-3xl" />
            <span className="text-2xl font-semibold text-white sm:text-3xl">Interview</span>
          </h1>
        </div>

        <div className="grid min-h-0 flex-1 items-stretch gap-4 lg:grid-cols-[minmax(0,1.2fr)_minmax(340px,420px)]">
          <HomeAccessPanel
            videoRef={videoRef}
            hasCameraPreview={hasCameraPreview}
            cameraStatus={cameraStatus}
            cameraError={cameraError}
            onRequestCamera={handleRequestCamera}
            permissions={permissions}
            onRequestPermissions={handleRequestPermissions}
            cameras={cameras}
            microphones={microphones}
            speakers={speakers}
            microphoneLevel={microphoneLevel}
            selectedCameraId={selectedCameraId}
            selectedMicrophoneId={selectedMicrophoneId}
            selectedSpeakerId={selectedSpeakerId}
            onCameraChange={selectCamera}
            onMicrophoneChange={selectMicrophone}
            onSpeakerChange={setSelectedSpeakerId}
          />
          <HomeSessionPanel
            invite={invite}
            inviteLoading={inviteLoading}
            candidateName={candidateName}
            onCandidateNameChange={setCandidateName}
            allGranted={allGranted}
            cameraReady={isCameraReady}
            isNoisyEnvironment={isNoisyEnvironment}
            error={error}
            isLoading={isLoading}
            onJoin={handleJoin}
            onDecline={handleDecline}
          />
        </div>
      </div>
    </div>
  );
};
