import { ReactNode } from 'react';
import { type AgentState, type RoomConnectionStatus } from '../../hooks';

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
  agentState?: AgentState | null;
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
  agentState = null,
  onEvaluate,
  onFinish
}: PanelLayoutProps) => {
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

  const hasProblems = problems.length > 0;
  const selectedIndex = hasProblems
    ? problems.findIndex((problem) => problem.id === selectedProblemId)
    : -1;
  const safeIndex = selectedIndex >= 0 ? selectedIndex : 0;
  const currentProblem = hasProblems ? problems[safeIndex] : null;
  const currentPosition = hasProblems ? safeIndex + 1 : 0;
  const totalProblems = problems.length;
  const isFirstProblem = !hasProblems || safeIndex === 0;
  const isLastProblem = !hasProblems || safeIndex === totalProblems - 1;
  const canNavigateProblems = Boolean(onProblemChange) && hasProblems;
  const hasLanguages = availableLanguages.length > 0;
  const agentStateLabel = agentState
    ? agentState.charAt(0).toUpperCase() + agentState.slice(1)
    : null;
  const agentStateColor = agentState === 'speaking'
    ? 'bg-green-500'
    : agentState === 'listening'
    ? 'bg-blue-500'
    : agentState === 'thinking'
    ? 'bg-yellow-500'
    : agentState === 'idle'
    ? 'bg-gray-500'
    : 'bg-gray-500';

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
            {agentStateLabel && (
              <div className="flex items-center gap-2 rounded-full bg-gray-700 px-3 py-1">
                <span className={`w-2 h-2 rounded-full ${agentStateColor}`} />
                <span className="text-sm text-gray-200">Agent: {agentStateLabel}</span>
              </div>
            )}
          </div>
          <div className="flex items-center gap-3">
            {canNavigateProblems ? (
              <div className="flex items-center gap-2">
                <button
                  type="button"
                  onClick={() => {
                    if (!onProblemChange || isFirstProblem) return;
                    onProblemChange(problems[safeIndex - 1].id);
                  }}
                  disabled={isLoading || isFirstProblem}
                  aria-label="Previous problem"
                  className="px-2 py-1 bg-gray-700 text-white rounded-md text-sm font-medium border border-gray-600 hover:bg-gray-600 disabled:bg-gray-600 disabled:text-gray-400 disabled:cursor-not-allowed transition-colors focus:outline-none focus:ring-2 focus:ring-blue-500"
                >
                  {'<'}
                </button>
                <span className="text-sm font-medium text-gray-100 whitespace-nowrap">
                  {currentProblem ? currentProblem.title : 'Problem'} ({currentPosition}/{totalProblems})
                </span>
                <button
                  type="button"
                  onClick={() => {
                    if (!onProblemChange || isLastProblem) return;
                    onProblemChange(problems[safeIndex + 1].id);
                  }}
                  disabled={isLoading || isLastProblem}
                  aria-label="Next problem"
                  className="px-2 py-1 bg-gray-700 text-white rounded-md text-sm font-medium border border-gray-600 hover:bg-gray-600 disabled:bg-gray-600 disabled:text-gray-400 disabled:cursor-not-allowed transition-colors focus:outline-none focus:ring-2 focus:ring-blue-500"
                >
                  {'>'}
                </button>
              </div>
            ) : null}
            {onLanguageChange && (
              <select
                value={hasLanguages ? (selectedLanguage || availableLanguages[0]) : ''}
                onChange={(e) => onLanguageChange(e.target.value)}
                disabled={isLoading || !hasLanguages}
                className="px-3 py-2 bg-gray-700 text-white rounded-md text-sm font-medium border border-gray-600 hover:bg-gray-600 disabled:bg-gray-600 disabled:cursor-not-allowed transition-colors focus:outline-none focus:ring-2 focus:ring-blue-500"
              >
                {hasLanguages ? (
                  availableLanguages.map((lang) => (
                    <option key={lang} value={lang}>
                      {lang.charAt(0).toUpperCase() + lang.slice(1)}
                    </option>
                  ))
                ) : (
                  <option value="">No languages configured</option>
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
