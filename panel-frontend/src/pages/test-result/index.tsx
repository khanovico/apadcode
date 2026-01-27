import { useState, useEffect, useRef } from 'react';
import { useLocation, useNavigate } from 'react-router-dom';
import { EvaluationMetrics, type Problem, evaluateInterview, deleteRoom } from '../../apis/panel';
import { INVITE_TOKEN_KEY } from '../../constants/storage';

interface StarRatingProps {
  rating: number;
  maxRating?: number;
}

const StarRating = ({ rating, maxRating = 5 }: StarRatingProps) => {
  const fullStars = Math.floor(rating);
  const hasHalfStar = rating % 1 >= 0.5;
  const emptyStars = maxRating - fullStars - (hasHalfStar ? 1 : 0);

  return (
    <div className="flex items-center gap-1">
      {Array.from({ length: fullStars }).map((_, i) => (
        <span key={`full-${i}`} className="text-yellow-400 text-2xl">★</span>
      ))}
      {hasHalfStar && (
        <span className="text-yellow-400 text-2xl">☆</span>
      )}
      {Array.from({ length: emptyStars }).map((_, i) => (
        <span key={`empty-${i}`} className="text-gray-400 text-2xl">★</span>
      ))}
      <span className="ml-2 text-gray-300 text-sm">({rating.toFixed(1)}/5.0)</span>
    </div>
  );
};

interface MetricCardProps {
  title: string;
  description: string;
  rating: number;
  reason?: string;
}

const MetricCard = ({ title, description, rating, reason }: MetricCardProps) => {
  return (
    <div className="bg-gray-800 rounded-lg p-6 border border-gray-700">
      <h3 className="text-lg font-semibold text-white mb-2 break-words">{title}</h3>
      <StarRating rating={rating} />
      <div className="mt-4">
        {reason && reason.trim() ? (
          <div>
            <p className="text-gray-400 text-xs mb-2 uppercase tracking-wide">Evaluation</p>
            <p className="text-gray-300 text-sm break-words leading-relaxed">{reason}</p>
          </div>
        ) : (
          <p className="text-gray-400 text-sm break-words">{description}</p>
        )}
      </div>
    </div>
  );
};

export const TestResultPage = () => {
  const location = useLocation();
  const navigate = useNavigate();
  
  const [evaluation, setEvaluation] = useState<{ metrics: EvaluationMetrics; summary: string } | undefined>(
    location.state?.evaluation as { metrics: EvaluationMetrics; summary: string } | undefined
  );
  const [isLoading, setIsLoading] = useState(location.state?.isLoading === true);
  const [error, setError] = useState<string | undefined>(location.state?.error as string | undefined);
  const problem = location.state?.problem as Problem | undefined;
  const roomName = location.state?.roomName as string | undefined;
  const inviteToken = ((location.state?.inviteToken as string | undefined) || sessionStorage.getItem(INVITE_TOKEN_KEY) || '').trim();
  const hasLoadedRef = useRef(false);
  const cancelledRef = useRef(false);

  useEffect(() => {
    if (hasLoadedRef.current || !isLoading || !roomName) {
      return;
    }

    hasLoadedRef.current = true;
    cancelledRef.current = false;
    let roomDeleted = false;

    const deleteRoomSafely = async (room: string) => {
      if (roomDeleted) {
        return;
      }
      try {
        await deleteRoom(room, inviteToken);
        roomDeleted = true;
      } catch (deleteErr) {
        console.error('Failed to delete room:', deleteErr);
      }
    };

    const loadEvaluation = async () => {
      setError(undefined);

      try {
        if (!inviteToken) {
          throw new Error('Missing invite token');
        }
        const evaluationResult = await evaluateInterview(roomName, inviteToken);
        setEvaluation(evaluationResult);
        setIsLoading(false);
        
        await deleteRoomSafely(roomName);
      } catch (err) {
        console.error('Failed to evaluate interview:', err);
        
        const errorMessage = err instanceof Error ? err.message : 'Failed to evaluate interview';
        setError(errorMessage);
        setIsLoading(false);
        
        await deleteRoomSafely(roomName);
      }
    };

    loadEvaluation();

    return () => {
      cancelledRef.current = true;
      if (!roomDeleted && roomName) {
        deleteRoomSafely(roomName).catch((err) => {
          console.error('Failed to delete room on unmount:', err);
        });
      }
    };
  }, [roomName]);

  const handleGoHome = () => {
    navigate('/');
  };

  if (error) {
    return (
      <div className="h-screen w-full flex items-center justify-center bg-gray-900 overflow-hidden">
        <div className="text-center space-y-6 max-w-md">
          <div className="text-red-400 text-xl font-semibold">Evaluation Error</div>
          <div className="text-gray-300">{error}</div>
          <button
            onClick={handleGoHome}
            className="px-6 py-3 bg-blue-600 hover:bg-blue-700 text-white rounded-lg font-medium transition-colors"
          >
            Go back to home
          </button>
        </div>
      </div>
    );
  }

  if (isLoading) {
    return (
      <div className="h-screen w-full flex items-center justify-center bg-gray-900 overflow-hidden">
        <div className="text-center space-y-6 max-w-md">
          <div className="flex justify-center">
            <svg className="w-12 h-12 text-blue-500 animate-spin" fill="none" stroke="currentColor" viewBox="0 0 24 24">
              <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M4 4v5h.582m15.356 2A8.001 8.001 0 004.582 9m0 0H9m11 11v-5h-.581m0 0a8.003 8.003 0 01-15.357-2m15.357 2H15" />
            </svg>
          </div>
          <div className="text-gray-300 text-xl font-semibold">Loading</div>
          <div className="text-gray-400 text-sm">Evaluating your interview session...</div>
        </div>
      </div>
    );
  }

  if (!evaluation && !error) {
    return (
      <div className="h-screen w-full flex items-center justify-center bg-gray-900 overflow-hidden">
        <div className="text-center space-y-6 max-w-md">
          <div className="text-gray-300 text-xl">No evaluation data available</div>
          <button
            onClick={handleGoHome}
            className="px-6 py-3 bg-blue-600 hover:bg-blue-700 text-white rounded-lg font-medium transition-colors"
          >
            Go back to home
          </button>
        </div>
      </div>
    );
  }

  if (!evaluation) {
    return null;
  }

  const { metrics, summary } = evaluation;

  const metricDefinitions = [
    {
      key: 'problem_understanding' as keyof EvaluationMetrics,
      reasonKey: 'problem_understanding_reason' as keyof EvaluationMetrics,
      title: 'Problem Understanding',
      description: 'How well the candidate understood the problem, asked clarifying questions, and identified key requirements.',
    },
    {
      key: 'code_quality' as keyof EvaluationMetrics,
      reasonKey: 'code_quality_reason' as keyof EvaluationMetrics,
      title: 'Code Quality',
      description: 'Cleanliness, readability, structure, and adherence to best practices in the code.',
    },
    {
      key: 'communication' as keyof EvaluationMetrics,
      reasonKey: 'communication_reason' as keyof EvaluationMetrics,
      title: 'Communication',
      description: 'Clarity of thought expression, approach explanation, and collaborative interaction.',
    },
    {
      key: 'problem_solving' as keyof EvaluationMetrics,
      reasonKey: 'problem_solving_reason' as keyof EvaluationMetrics,
      title: 'Problem Solving',
      description: 'Effectiveness of approach, logical breakdown, and consideration of edge cases.',
    },
    {
      key: 'technical_knowledge' as keyof EvaluationMetrics,
      reasonKey: 'technical_knowledge_reason' as keyof EvaluationMetrics,
      title: 'Technical Knowledge',
      description: 'Understanding of algorithms, data structures, and language-specific features.',
    },
  ];

  const averageRating = (
    metrics.problem_understanding +
    metrics.code_quality +
    metrics.communication +
    metrics.problem_solving +
    metrics.technical_knowledge
  ) / 5;

  return (
    <div className="h-screen w-full overflow-auto bg-gray-900 text-white">
      <div className="container mx-auto px-6 py-12 max-w-6xl">
        <div className="mb-8">
          <h1 className="text-4xl font-bold mb-2">Test Results</h1>
          {problem && (
            <p className="text-gray-400 text-lg break-words">
              Problem: <span className="text-white font-medium">{problem.title}</span>
            </p>
          )}
        </div>

        <div className="mb-8 bg-gray-800 rounded-lg p-6 border border-gray-700">
          <h2 className="text-2xl font-semibold mb-4">Overall Performance</h2>
          <div className="flex items-center gap-4">
            <StarRating rating={averageRating} />
            <span className="text-xl text-gray-300">
              Average: {averageRating.toFixed(1)}/5.0
            </span>
          </div>
        </div>

        {summary && (
          <div className="mb-8 bg-gray-800 rounded-lg p-6 border border-gray-700">
            <h2 className="text-2xl font-semibold mb-4">Evaluation Summary</h2>
            <p className="text-gray-300 leading-relaxed break-words">{summary}</p>
          </div>
        )}

        <div className="mb-8">
          <h2 className="text-2xl font-semibold mb-6">Detailed Metrics</h2>
          <div className="grid grid-cols-1 md:grid-cols-2 gap-6">
            {metricDefinitions.map((metric) => (
              <MetricCard
                key={metric.key}
                title={metric.title}
                description={metric.description}
                rating={metrics[metric.key] as number}
                reason={metrics[metric.reasonKey] as string | undefined}
              />
            ))}
          </div>
        </div>

        <div className="flex justify-center">
          <button
            onClick={handleGoHome}
            className="px-8 py-3 bg-blue-600 hover:bg-blue-700 text-white rounded-lg font-medium transition-colors"
          >
            Go back to home
          </button>
        </div>
      </div>
    </div>
  );
};
