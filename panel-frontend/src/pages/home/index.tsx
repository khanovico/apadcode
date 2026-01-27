import { useState } from 'react';
import { useNavigate } from 'react-router-dom';
import { fetchRandomProblem, joinSession } from '../../apis/panel';
import { useMediaPermissions } from '../../hooks';
import { PermissionStatus } from '../../components';

export const HomePage = () => {
  const navigate = useNavigate();
  const [isLoading, setIsLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const { permissions, allGranted, requestPermissions } = useMediaPermissions();

  const handleRequestPermissions = async () => {
    await requestPermissions();
  };

  const handleJoin = async () => {
    if (!allGranted) {
      setError('Please allow microphone and speaker access to join the session');
      return;
    }

    setIsLoading(true);
    setError(null);
    try {
      const problem = await fetchRandomProblem();
      const joinData = await joinSession(problem.id);
      navigate('/panel', { state: { livekit: joinData, problem } });
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Failed to join session');
      console.error('Failed to join session:', err);
    } finally {
      setIsLoading(false);
    }
  };

  return (
    <div className="h-screen w-screen flex items-center justify-center bg-gray-900">
      <div className="text-center space-y-8 max-w-md w-full px-6">
        <h1 className="text-6xl font-bold text-white mb-4">APAD Code</h1>
        <p className="text-xl text-gray-400 mb-8">Join the session</p>
        
        <div className="flex items-center gap-3 mb-6 justify-center">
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
          <div className="text-red-400 mb-4 text-sm">{error}</div>
        )}

        {!allGranted && (
          <p className="text-sm text-gray-500 mb-4">
            Please allow microphone and speaker access to continue
          </p>
        )}

        <button
          onClick={handleJoin}
          disabled={isLoading || !allGranted}
          className="px-8 py-4 bg-blue-600 hover:bg-blue-700 disabled:bg-gray-600 disabled:cursor-not-allowed text-white rounded-lg text-lg font-semibold transition-colors shadow-lg hover:shadow-xl w-50"
        >
          {isLoading ? 'Joining...' : 'Join'}
        </button>
      </div>
    </div>
  );
};

