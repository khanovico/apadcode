import type { Problem } from '../../apis/panel';
import { MarkdownBlock } from '../MarkdownBlock';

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

  return (
    <div className="h-full w-full bg-gray-800 text-gray-100 overflow-auto problem-scrollbar">
      <div className="p-6">
        <div className="mb-4 pb-4 border-b border-gray-700">
          <h2 className="text-2xl font-bold text-white mb-2">{problem.title}</h2>
          <span className="inline-block px-3 py-1 bg-gray-700 text-gray-300 rounded-md text-xs font-medium">
            {problem.difficulty}
          </span>
        </div>
        <div className="text-sm leading-relaxed">
          <MarkdownBlock content={problem.description} />
        </div>
        {problem.inputSpec ? (
          <div className="mt-6 pt-4 border-t border-gray-700">
            <h3 className="text-lg font-semibold mb-2">Input Format</h3>
            <div className="text-sm text-gray-300 whitespace-pre-wrap">
              <MarkdownBlock content={problem.inputSpec} />
            </div>
          </div>
        ) : null}
        {problem.outputSpec ? (
          <div className="mt-6 pt-4 border-t border-gray-700">
            <h3 className="text-lg font-semibold mb-2">Output Format</h3>
            <div className="text-sm text-gray-300 whitespace-pre-wrap">
              <MarkdownBlock content={problem.outputSpec} />
            </div>
          </div>
        ) : null}
        {problem.constraints ? (
          <div className="mt-6 pt-4 border-t border-gray-700">
            <h3 className="text-lg font-semibold mb-2">Constraints</h3>
            <div className="text-sm text-gray-300 whitespace-pre-wrap">
              <MarkdownBlock content={problem.constraints} />
            </div>
          </div>
        ) : null}
        {problem.samples && problem.samples.length > 0 ? (
          <div className="mt-6 pt-4 border-t border-gray-700">
            <h3 className="text-lg font-semibold mb-3">Samples</h3>
            <div className="space-y-4">
              {problem.samples.map((sample, index) => (
                <div key={`${sample.input}-${index}`} className="rounded-lg border border-gray-700 bg-gray-900 p-4">
                  <div className="text-xs uppercase text-gray-400 mb-2">Sample {index + 1}</div>
                  <div className="text-sm text-gray-300 mb-2">
                    <div className="font-semibold text-gray-200">Input</div>
                    <pre className="whitespace-pre-wrap">{sample.input}</pre>
                  </div>
                  <div className="text-sm text-gray-300">
                    <div className="font-semibold text-gray-200">Output</div>
                    <pre className="whitespace-pre-wrap">{sample.output}</pre>
                  </div>
                </div>
              ))}
            </div>
          </div>
        ) : null}
      </div>
    </div>
  );
};
