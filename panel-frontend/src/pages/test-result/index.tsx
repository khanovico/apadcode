import { useState, useEffect, type FormEvent } from 'react';
import { useLocation, useNavigate } from 'react-router-dom';
import { EvaluationCriterion, type Problem, deleteRoom, submitExperienceFeedback } from '../../apis/panel';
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

interface ExperienceRatingProps {
  value: number;
  onChange: (value: number) => void;
  disabled?: boolean;
}

const ExperienceRating = ({ value, onChange, disabled = false }: ExperienceRatingProps) => {
  return (
    <div className="flex items-center gap-2" role="radiogroup" aria-label="Rate your interview experience">
      {Array.from({ length: 5 }).map((_, index) => {
        const score = index + 1;
        const isSelected = score <= value;
        return (
          <button
            key={score}
            type="button"
            role="radio"
            aria-checked={value === score}
            aria-label={`${score} star${score > 1 ? 's' : ''}`}
            disabled={disabled}
            onClick={() => onChange(score)}
            className={`text-3xl leading-none transition-colors ${isSelected ? 'text-yellow-400' : 'text-gray-500'} ${
              disabled ? 'cursor-not-allowed opacity-70' : 'hover:text-yellow-300'
            }`}
          >
            ★
          </button>
        );
      })}
      <span className="ml-2 text-sm text-gray-300">{value > 0 ? `${value}/5` : 'Select a rating'}</span>
    </div>
  );
};

interface ExperienceFeedbackSectionProps {
  experienceRating: number;
  onRatingChange: (value: number) => void;
  experienceComment: string;
  onCommentChange: (value: string) => void;
  feedbackSubmitted: boolean;
  feedbackSubmitting: boolean;
  submitError: string | null;
  onSubmit: (event: FormEvent<HTMLFormElement>) => void;
  onGoHome: () => void;
}

const ExperienceFeedbackSection = ({
  experienceRating,
  onRatingChange,
  experienceComment,
  onCommentChange,
  feedbackSubmitted,
  feedbackSubmitting,
  submitError,
  onSubmit,
  onGoHome,
}: ExperienceFeedbackSectionProps) => {
  return (
    <section className="mb-8">
      <div className="bg-gray-800 rounded-lg p-6 border border-gray-700 max-w-3xl mx-auto">
        <h2 className="text-2xl font-semibold mb-2">Rate your experience</h2>
        <p className="text-gray-300 text-sm mb-4">
          Your feedback helps us improve interview quality and fairness.{' '}
          <a
            href="https://www.apadcode.com"
            target="_blank"
            rel="noreferrer"
            className="text-blue-300 hover:text-blue-200 underline underline-offset-2"
          >
            Visit our website
          </a>
          .
        </p>
        <form className="space-y-4" onSubmit={onSubmit}>
          <ExperienceRating value={experienceRating} onChange={onRatingChange} disabled={feedbackSubmitted} />
          <div>
            <label htmlFor="experience-comment" className="text-sm text-gray-200 font-medium block mb-2">
              Tell us more (optional)
            </label>
            <textarea
              id="experience-comment"
              rows={4}
              maxLength={1000}
              value={experienceComment}
              onChange={(event) => onCommentChange(event.target.value)}
              disabled={feedbackSubmitted}
              placeholder="What worked well, and what should we improve?"
              className="w-full rounded-lg border border-gray-600 bg-gray-900 px-3 py-2 text-gray-100 placeholder:text-gray-500 focus:outline-none focus:ring-2 focus:ring-blue-500 disabled:opacity-70 disabled:cursor-not-allowed"
            />
            <p className="text-xs text-gray-400 mt-1">{experienceComment.length}/1000</p>
          </div>
          <div className="flex items-center justify-between gap-3">
            <button
              type="submit"
              disabled={feedbackSubmitted || feedbackSubmitting || experienceRating === 0}
              className="px-5 py-2.5 rounded-lg bg-emerald-600 hover:bg-emerald-700 disabled:bg-gray-600 disabled:cursor-not-allowed transition-colors text-white font-medium"
            >
              {feedbackSubmitted ? 'Feedback submitted' : feedbackSubmitting ? 'Submitting...' : 'Submit feedback'}
            </button>
            <button
              type="button"
              onClick={onGoHome}
              className="px-5 py-2.5 rounded-lg bg-blue-600 hover:bg-blue-700 transition-colors text-white font-medium"
            >
              Go back to home
            </button>
          </div>
          {feedbackSubmitted ? <p className="text-emerald-300 text-sm">Thanks for your feedback.</p> : null}
          {submitError ? <p className="text-red-300 text-sm">{submitError}</p> : null}
        </form>
      </div>
    </section>
  );
};

export const TestResultPage = () => {
  const location = useLocation();
  const navigate = useNavigate();
  
  const [evaluation] = useState<{ criteria: EvaluationCriterion[]; summary: string; overall_score: number } | undefined>(
    location.state?.evaluation as { criteria: EvaluationCriterion[]; summary: string; overall_score: number } | undefined
  );
  const [isLoading, setIsLoading] = useState(location.state?.isLoading === true);
  const [error] = useState<string | undefined>(location.state?.error as string | undefined);
  const skipEvaluation = location.state?.skipEvaluation === true;
  const resultEmailPending = location.state?.resultEmailPending === true;
  const problem = location.state?.problem as Problem | undefined;
  const roomName = location.state?.roomName as string | undefined;
  const inviteToken = ((location.state?.inviteToken as string | undefined) || sessionStorage.getItem(INVITE_TOKEN_KEY) || '').trim();
  const [experienceRating, setExperienceRating] = useState(0);
  const [experienceComment, setExperienceComment] = useState('');
  const [feedbackSubmitted, setFeedbackSubmitted] = useState(false);
  const [feedbackSubmitting, setFeedbackSubmitting] = useState(false);
  const [submitError, setSubmitError] = useState<string | null>(null);

  useEffect(() => {
    if (!skipEvaluation && !resultEmailPending) {
      return;
    }
    if (roomName && inviteToken) {
      deleteRoom(roomName, inviteToken).catch((deleteErr) => {
        console.error('Failed to delete room:', deleteErr);
      });
    }
    setIsLoading(false);
  }, [skipEvaluation, resultEmailPending, roomName, inviteToken]);

  const handleGoHome = () => {
    navigate('/');
  };

  const handleFeedbackSubmit = async (event: FormEvent<HTMLFormElement>) => {
    event.preventDefault();
    if (feedbackSubmitted || feedbackSubmitting || experienceRating === 0) {
      return;
    }
    if (!inviteToken) {
      setSubmitError('Session is missing. Please reopen the invite link and try again.');
      return;
    }

    setFeedbackSubmitting(true);
    setSubmitError(null);
    try {
      await submitExperienceFeedback(
        inviteToken,
        experienceRating,
        experienceComment.trim() ? experienceComment.trim() : undefined,
      );
      setFeedbackSubmitted(true);
    } catch (err) {
      const msg = err instanceof Error ? err.message : 'Failed to submit feedback';
      setSubmitError(msg);
    } finally {
      setFeedbackSubmitting(false);
    }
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
          <div className="text-gray-300 text-xl font-semibold">Processing...</div>
          <div className="text-gray-400 text-sm">We are preparing your results.</div>
        </div>
      </div>
    );
  }

  if (resultEmailPending) {
    return (
      <div className="min-h-screen w-full bg-gray-900 text-white flex items-center justify-center p-6">
        <div className="w-full max-w-4xl">
          <div className="mb-8 text-center space-y-3">
            <div className="text-white text-3xl font-semibold">Thank you!</div>
            <div className="text-gray-300">Your interview result will be emailed to you shortly.</div>
          </div>
          <ExperienceFeedbackSection
            experienceRating={experienceRating}
            onRatingChange={setExperienceRating}
            experienceComment={experienceComment}
            onCommentChange={setExperienceComment}
            feedbackSubmitted={feedbackSubmitted}
            feedbackSubmitting={feedbackSubmitting}
            submitError={submitError}
            onSubmit={handleFeedbackSubmit}
            onGoHome={handleGoHome}
          />
        </div>
      </div>
    );
  }

  if (skipEvaluation) {
    return (
      <div className="min-h-screen w-full bg-gray-900 text-white flex items-center justify-center p-6">
        <div className="w-full max-w-4xl">
          <div className="mb-8 text-center space-y-3">
            <div className="text-white text-3xl font-semibold">Thank you!</div>
            <div className="text-gray-300">Your interview has been submitted.</div>
          </div>
          <ExperienceFeedbackSection
            experienceRating={experienceRating}
            onRatingChange={setExperienceRating}
            experienceComment={experienceComment}
            onCommentChange={setExperienceComment}
            feedbackSubmitted={feedbackSubmitted}
            feedbackSubmitting={feedbackSubmitting}
            submitError={submitError}
            onSubmit={handleFeedbackSubmit}
            onGoHome={handleGoHome}
          />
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

  const { criteria, summary, overall_score } = evaluation;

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
            <StarRating rating={overall_score} />
            <span className="text-xl text-gray-300">
              Average: {overall_score.toFixed(1)}/5.0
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
            {criteria.map((metric) => (
              <MetricCard
                key={metric.id}
                title={metric.name}
                description={metric.description || 'No description available.'}
                rating={metric.score}
                reason={metric.reason}
              />
            ))}
          </div>
        </div>

        <ExperienceFeedbackSection
          experienceRating={experienceRating}
          onRatingChange={setExperienceRating}
          experienceComment={experienceComment}
          onCommentChange={setExperienceComment}
          feedbackSubmitted={feedbackSubmitted}
          feedbackSubmitting={feedbackSubmitting}
          submitError={submitError}
          onSubmit={handleFeedbackSubmit}
          onGoHome={handleGoHome}
        />
      </div>
    </div>
  );
};
