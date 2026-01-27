import { useRef, useEffect } from 'react';

interface TerminalBarProps {
  onRun: () => void;
  isRunning: boolean;
  executionTime?: number | null;
  result?: 'success' | 'failed' | null;
}

export const TerminalBar = ({ onRun, isRunning, executionTime, result }: TerminalBarProps) => {
  return (
    <div className="flex items-center justify-between px-4 py-2 bg-gray-800 border-b border-gray-700 h-full">
      <div className="flex items-center gap-2">
        <span className="text-sm font-medium text-gray-300">Terminal</span>
        {result && executionTime !== null && executionTime !== undefined && (
          <div className="flex items-center gap-3 ml-4">
            {result === 'success' ? (
              <div className="flex items-center gap-1.5 text-green-400">
                <svg className="w-4 h-4" fill="currentColor" viewBox="0 0 20 20">
                  <path fillRule="evenodd" d="M10 18a8 8 0 100-16 8 8 0 000 16zm3.707-9.293a1 1 0 00-1.414-1.414L9 10.586 7.707 9.293a1 1 0 00-1.414 1.414l2 2a1 1 0 001.414 0l4-4z" clipRule="evenodd" />
                </svg>
                <span className="text-xs font-medium">Success</span>
              </div>
            ) : (
              <div className="flex items-center gap-1.5 text-red-400">
                <svg className="w-4 h-4" fill="currentColor" viewBox="0 0 20 20">
                  <path fillRule="evenodd" d="M10 18a8 8 0 100-16 8 8 0 000 16zM8.707 7.293a1 1 0 00-1.414 1.414L8.586 10l-1.293 1.293a1 1 0 101.414 1.414L10 11.414l1.293 1.293a1 1 0 001.414-1.414L11.414 10l1.293-1.293a1 1 0 00-1.414-1.414L10 8.586 8.707 7.293z" clipRule="evenodd" />
                </svg>
                <span className="text-xs font-medium">Failed</span>
              </div>
            )}
            <span className="text-xs text-gray-400">
              {executionTime < 1000 ? `${executionTime.toFixed(0)}ms` : `${(executionTime / 1000).toFixed(2)}s`}
            </span>
          </div>
        )}
      </div>
      <button
        onClick={onRun}
        disabled={isRunning}
        className="px-4 py-1.5 text-sm font-medium text-white bg-blue-600 hover:bg-blue-700 disabled:bg-gray-600 disabled:cursor-not-allowed rounded transition-colors flex items-center gap-2"
      >
        {isRunning ? (
          <>
            <svg className="animate-spin h-4 w-4" xmlns="http://www.w3.org/2000/svg" fill="none" viewBox="0 0 24 24">
              <circle className="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" strokeWidth="4"></circle>
              <path className="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4zm2 5.291A7.962 7.962 0 014 12H0c0 3.042 1.135 5.824 3 7.938l3-2.647z"></path>
            </svg>
            Running...
          </>
        ) : (
          <>
            <svg className="w-4 h-4" fill="none" stroke="currentColor" viewBox="0 0 24 24">
              <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M14.752 11.168l-3.197-2.132A1 1 0 0010 9.87v4.263a1 1 0 001.555.832l3.197-2.132a1 1 0 000-1.664z" />
              <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M21 12a9 9 0 11-18 0 9 9 0 0118 0z" />
            </svg>
            Run
          </>
        )}
      </button>
    </div>
  );
};

interface TerminalOutputProps {
  output: string;
  error?: string | null;
}

export const TerminalOutput = ({ output, error }: TerminalOutputProps) => {
  const outputRef = useRef<HTMLDivElement>(null);

  useEffect(() => {
    if (outputRef.current) {
      outputRef.current.scrollTop = outputRef.current.scrollHeight;
    }
  }, [output, error]);

  return (
    <div
      ref={outputRef}
      className="terminal-output-scrollbar h-full overflow-auto px-4 py-3 font-mono text-sm text-gray-100 bg-gray-900"
      style={{ whiteSpace: 'pre-wrap', wordBreak: 'break-word' }}
    >
      {error ? (
        <div className="text-red-400">
          <span className="font-semibold">Error: </span>
          {error}
        </div>
      ) : output ? (
        <div className="text-gray-100">
          {output}
        </div>
      ) : (
        <div className="text-gray-500">
          No output yet. Click Run to execute your code.
        </div>
      )}
    </div>
  );
};

