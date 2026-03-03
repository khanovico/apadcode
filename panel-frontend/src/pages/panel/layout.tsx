import { ReactNode, useState } from 'react';
import { Button, ConfirmDialog, Dropdown, Logo } from '../../components';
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
  timeLeftSeconds?: number | null;
}

const formatTimeLeft = (seconds: number): string => {
  const total = Math.max(0, Math.floor(seconds));
  const hours = Math.floor(total / 3600);
  const minutes = Math.floor((total % 3600) / 60);
  const remainingSeconds = total % 60;

  if (hours > 0) {
    return `${hours}:${minutes.toString().padStart(2, '0')}:${remainingSeconds.toString().padStart(2, '0')}`;
  }

  return `${minutes.toString().padStart(2, '0')}:${remainingSeconds.toString().padStart(2, '0')}`;
};

const getTimeLeftTone = (seconds: number | null | undefined) => {
  if (typeof seconds !== 'number' || Number.isNaN(seconds) || seconds < 0) {
    return {
      container: 'bg-gray-700 border border-gray-600',
      label: 'text-gray-300',
      value: 'text-gray-200',
    };
  }

  if (seconds <= 300) {
    return {
      container: 'bg-red-900/40 border border-red-500/60',
      label: 'text-red-200',
      value: 'text-red-100',
    };
  }

  if (seconds <= 900) {
    return {
      container: 'bg-amber-900/30 border border-amber-500/50',
      label: 'text-amber-200',
      value: 'text-amber-100',
    };
  }

  return {
    container: 'bg-emerald-900/25 border border-emerald-500/40',
    label: 'text-emerald-200',
    value: 'text-emerald-100',
  };
};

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
  onFinish,
  timeLeftSeconds = null,
}: PanelLayoutProps) => {
  const [showFinishConfirm, setShowFinishConfirm] = useState(false);
  const shouldConfirmMidInterviewFinish =
    roomStatus === 'connected' && agentState !== 'left_room';

  const handleFinishClick = () => {
    if (!onFinish || isLoading) {
      return;
    }
    if (shouldConfirmMidInterviewFinish) {
      setShowFinishConfirm(true);
      return;
    }
    onFinish();
  };

  const handleFinishConfirm = () => {
    setShowFinishConfirm(false);
    onFinish?.();
  };

  const handleFinishCancel = () => {
    setShowFinishConfirm(false);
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
  const languageOptions = availableLanguages.map((language) => ({
    label: language.charAt(0).toUpperCase() + language.slice(1),
    value: language,
  }));
  const agentStateLabel = agentState === 'left_room'
    ? 'Interviewer left room'
    : agentState
    ? agentState.charAt(0).toUpperCase() + agentState.slice(1)
    : null;
  const agentStateColor = agentState === 'speaking'
    ? 'bg-green-500'
    : agentState === 'listening'
    ? 'bg-blue-500'
    : agentState === 'thinking'
    ? 'bg-yellow-500'
    : agentState === 'left_room'
    ? 'bg-orange-500'
    : agentState === 'idle'
    ? 'bg-gray-500'
    : 'bg-gray-500';
  const timeLeftTone = getTimeLeftTone(timeLeftSeconds);
  const timeLeftValue =
    typeof timeLeftSeconds === 'number' && !Number.isNaN(timeLeftSeconds) && timeLeftSeconds >= 0
      ? `${formatTimeLeft(timeLeftSeconds)} left`
      : 'No limit';

  return (
    <div className="h-screen w-screen flex flex-col bg-gray-900 overflow-hidden">
      <header className="bg-gray-800 border-b border-gray-700 px-4 py-2 flex-shrink-0">
        <div className="flex items-center justify-between gap-2">
          <div className="flex items-center gap-3">
            <div className="flex items-center gap-2">
              <Logo size="sm" />
              {testName ? (
                <span className="text-xs text-gray-400">· {testName}</span>
              ) : null}
            </div>
            <div className="flex items-center gap-1.5">
              <div className={`h-1.5 w-1.5 rounded-full ${
                roomStatus === 'connected' ? 'bg-green-500' :
                roomStatus === 'connecting' ? 'bg-yellow-500' :
                roomStatus === 'error' ? 'bg-red-500' :
                'bg-gray-500'
              }`} />
              <span className="text-xs text-gray-300">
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
              <div className="flex items-center gap-1.5 rounded-full bg-gray-700 px-2 py-0.5">
                <span className={`h-1.5 w-1.5 rounded-full ${agentStateColor}`} />
                <span className="text-xs text-gray-200">
                  {agentState === 'left_room' ? agentStateLabel : `Agent: ${agentStateLabel}`}
                </span>
              </div>
            )}
            <div
              className={`inline-flex h-6 items-center gap-2 rounded-full px-2.5 ${timeLeftTone.container}`}
              role="status"
              aria-live="polite"
              aria-label={`Time left ${timeLeftValue}`}
            >
              <span className={`text-[10px] uppercase tracking-wide leading-none ${timeLeftTone.label}`}>Time left</span>
              <span className="h-3 w-px bg-gray-500/60" />
              <span className={`text-xs font-semibold tabular-nums leading-none ${timeLeftTone.value}`}>{timeLeftValue}</span>
            </div>
          </div>
          <div className="flex min-w-0 items-center gap-2">
            {canNavigateProblems ? (
              <div className="flex min-w-[14rem] flex-1 items-center overflow-hidden rounded-md border border-gray-700 bg-gray-800/60">
                <Button
                  variant="neutral"
                  size="xs"
                  iconOnly
                  className="rounded-none border-0 border-r border-gray-700 bg-transparent text-gray-300 hover:bg-gray-700/70 hover:text-white"
                  onClick={() => {
                    if (!onProblemChange || isFirstProblem) return;
                    onProblemChange(problems[safeIndex - 1].id);
                  }}
                  disabled={isLoading || isFirstProblem}
                  aria-label="Previous problem"
                >
                  <svg className="h-3 w-3" viewBox="0 0 20 20" fill="none" stroke="currentColor">
                    <path d="M12.5 5L7.5 10L12.5 15" strokeWidth="1.8" strokeLinecap="round" strokeLinejoin="round" />
                  </svg>
                </Button>
                <div className="min-w-0 flex h-6 flex-1 items-center gap-1 px-2 text-[10px] leading-none">
                  <span className="shrink-0 text-[10px] text-gray-400 tabular-nums">{currentPosition} of {totalProblems}</span>
                  <span className="h-2.5 w-px bg-gray-700" />
                  <span className="min-w-0 flex-1 truncate font-medium text-gray-100">
                    {currentProblem ? currentProblem.title : 'Problem'}
                  </span>
                </div>
                <Button
                  variant="neutral"
                  size="xs"
                  iconOnly
                  className="rounded-none border-0 border-l border-gray-700 bg-transparent text-gray-300 hover:bg-gray-700/70 hover:text-white"
                  onClick={() => {
                    if (!onProblemChange || isLastProblem) return;
                    onProblemChange(problems[safeIndex + 1].id);
                  }}
                  disabled={isLoading || isLastProblem}
                  aria-label="Next problem"
                >
                  <svg className="h-3 w-3" viewBox="0 0 20 20" fill="none" stroke="currentColor">
                    <path d="M7.5 5L12.5 10L7.5 15" strokeWidth="1.8" strokeLinecap="round" strokeLinejoin="round" />
                  </svg>
                </Button>
              </div>
            ) : null}
            {onLanguageChange && (
              <Dropdown
                value={hasLanguages ? (selectedLanguage || availableLanguages[0]) : ''}
                options={languageOptions}
                onChange={onLanguageChange}
                disabled={isLoading || !hasLanguages}
                placeholder="No languages configured"
                closeOnSelect
                className="compact-dropdown panel-language-dropdown w-36 min-w-[9rem] shrink-0"
              />
            )}
            {/* <Button
              variant="primary"
              size="xs"
              className="shrink-0"
              onClick={handleEvaluate}
              disabled={!onEvaluate || roomStatus !== 'connected' || isLoading}
            >
              Evaluate
            </Button> */}
            <Button
              variant="success"
              size="xs"
              className="shrink-0"
              onClick={handleFinishClick}
              disabled={!onFinish || isLoading}
            >
              Finish
            </Button>
          </div>
        </div>
      </header>
      <ConfirmDialog
        open={showFinishConfirm && shouldConfirmMidInterviewFinish}
        title="Finish interview?"
        message="The interviewer is still in the room. Finishing now will stop the interview mid-session and proceed to results. You cannot rejoin this session."
        confirmLabel="Finish now"
        cancelLabel="Keep session"
        isConfirmDisabled={isLoading}
        onConfirm={handleFinishConfirm}
        onCancel={handleFinishCancel}
      />
      <main className="flex-1 w-full overflow-hidden" style={{ minHeight: 0 }}>
        {children}
      </main>
    </div>
  );
};
