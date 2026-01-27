import { ReactNode } from 'react';
import { useLocation } from 'react-router-dom';
import { type RoomConnectionStatus } from '../../hooks';

interface PanelLayoutProps {
  children: ReactNode;
  isLoading?: boolean;
  selectedLanguage?: string;
  onLanguageChange?: (language: string) => void;
  availableLanguages?: string[];
  testName?: string;
  problems?: { id: string; title: string }[];
  selectedProblemId?: string;
  onProblemChange?: (problemId: string) => void;
  roomStatus?: RoomConnectionStatus;
  roomError?: string | null;
  onEvaluate?: () => void;
  onFinish?: () => void;
}

export const PanelLayout = ({ 
  children, 
  isLoading,
  selectedLanguage,
  onLanguageChange,
  availableLanguages = [],
  testName,
  problems = [],
  selectedProblemId,
  onProblemChange,
  roomStatus = 'disconnected',
  roomError = null,
  onEvaluate,
  onFinish
}: PanelLayoutProps) => {
  const location = useLocation();
  const livekitData = location.state?.livekit as { room_name: string } | undefined;

  const handleEvaluate = async () => {
    if (onEvaluate) {
      onEvaluate();
    }
  };

  const handleFinish = async () => {
    if (onFinish) {
      onFinish();
    }
  };

  return (
    <div className="h-screen w-screen flex flex-col bg-gray-900 overflow-hidden">
      <header className="bg-gray-800 border-b border-gray-700 px-6 py-4 flex-shrink-0">
        <div className="flex items-center justify-between gap-4">
          <div className="flex items-center gap-4">
            <div className="flex items-center gap-3">
              <h1 className="text-xl font-semibold text-white">APAD Code</h1>
              {testName ? (
                <span className="text-sm text-gray-400">· {testName}</span>
              ) : null}
            </div>
            {livekitData && (
              <div className="flex items-center gap-2">
                <div className={`w-2 h-2 rounded-full ${
                  roomStatus === 'connected' ? 'bg-green-500' :
                  roomStatus === 'connecting' ? 'bg-yellow-500' :
                  roomStatus === 'error' ? 'bg-red-500' :
                  'bg-gray-500'
                }`} />
                <span className="text-sm text-gray-300">
                  {roomStatus === 'connected' ? 'Connected' :
                   roomStatus === 'connecting' ? 'Connecting...' :
                   roomStatus === 'error' ? 'Connection Error' :
                   'Disconnected'}
                </span>
                {roomError && (
                  <span className="text-xs text-red-400" title={roomError}>
                    ⚠️
                  </span>
                )}
              </div>
            )}
          </div>
          <div className="flex items-center gap-3">
            {onProblemChange && problems.length > 0 ? (
              <select
                value={selectedProblemId}
                onChange={(e) => onProblemChange(e.target.value)}
                disabled={isLoading}
                className="px-3 py-2 bg-gray-700 text-white rounded-md text-sm font-medium border border-gray-600 hover:bg-gray-600 disabled:bg-gray-600 disabled:cursor-not-allowed transition-colors focus:outline-none focus:ring-2 focus:ring-blue-500"
              >
                {problems.map((problem) => (
                  <option key={problem.id} value={problem.id}>
                    {problem.title}
                  </option>
                ))}
              </select>
            ) : null}
            {onLanguageChange && (
              <select
                value={selectedLanguage || 'python'}
                onChange={(e) => onLanguageChange(e.target.value)}
                disabled={isLoading}
                className="px-3 py-2 bg-gray-700 text-white rounded-md text-sm font-medium border border-gray-600 hover:bg-gray-600 disabled:bg-gray-600 disabled:cursor-not-allowed transition-colors focus:outline-none focus:ring-2 focus:ring-blue-500"
              >
                {availableLanguages.length > 0 ? (
                  availableLanguages.map((lang) => (
                    <option key={lang} value={lang}>
                      {lang.charAt(0).toUpperCase() + lang.slice(1)}
                    </option>
                  ))
                ) : (
                  <>
                    <option value="python">Python</option>
                    <option value="javascript">JavaScript</option>
                    <option value="typescript">TypeScript</option>
                    <option value="java">Java</option>
                    <option value="cpp">C++</option>
                  </>
                )}
              </select>
            )}
            <button
              onClick={handleEvaluate}
              disabled={!onEvaluate || roomStatus !== 'connected' || isLoading}
              className="px-4 py-2 bg-blue-600 hover:bg-blue-700 disabled:bg-gray-600 disabled:cursor-not-allowed text-white rounded-md text-sm font-medium transition-colors"
            >
              Evaluate
            </button>
            <button
              onClick={handleFinish}
              disabled={!onFinish || isLoading}
              className="px-4 py-2 bg-green-600 hover:bg-green-700 disabled:bg-gray-600 disabled:cursor-not-allowed text-white rounded-md text-sm font-medium transition-colors"
            >
              Finish
            </button>
          </div>
        </div>
      </header>
      <main className="flex-1 w-full overflow-hidden" style={{ minHeight: 0 }}>
        {children}
      </main>
    </div>
  );
};
