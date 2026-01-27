import { parseProblemText, renderParsedProblem } from '../../utils/problemParser';
import type { Problem } from '../../apis/panel';

interface ProblemShowProps {
  problem?: Problem | null;
  isLoading?: boolean;
}

export const ProblemShow = ({ problem, isLoading }: ProblemShowProps) => {
  if (isLoading) {
    return (
      <div className="h-full w-full bg-gray-800 text-gray-100 overflow-auto problem-scrollbar">
        <div className="p-6 flex items-center justify-center h-full">
          <div className="text-gray-400">Loading problem...</div>
        </div>
      </div>
    );
  }

  if (!problem) {
    return (
      <div className="h-full w-full bg-gray-800 text-gray-100 overflow-auto problem-scrollbar">
        <div className="p-6 flex items-center justify-center h-full">
          <div className="text-gray-400">No problem loaded</div>
        </div>
      </div>
    );
  }

  const parsedLines = parseProblemText(problem.description);
  const renderedContent = renderParsedProblem(parsedLines);

  return (
    <div className="h-full w-full bg-gray-800 text-gray-100 overflow-auto problem-scrollbar">
      <div className="p-6">
        <div className="mb-4 pb-4 border-b border-gray-700">
          <h2 className="text-2xl font-bold text-white mb-2">{problem.title}</h2>
          <span className="inline-block px-3 py-1 bg-gray-700 text-gray-300 rounded-md text-xs font-medium">
            {problem.difficulty}
          </span>
        </div>
        <div className="whitespace-pre-wrap text-sm leading-relaxed">
          {renderedContent}
        </div>
        {problem.constraints && (
          <div className="mt-6 pt-4 border-t border-gray-700">
            <h3 className="text-lg font-semibold mb-2">Constraints</h3>
            <div className="text-sm text-gray-300 whitespace-pre-wrap">
              {problem.constraints}
            </div>
          </div>
        )}
      </div>
    </div>
  );
};

