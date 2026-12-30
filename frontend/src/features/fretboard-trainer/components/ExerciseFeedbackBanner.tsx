import type { AnswerFeedbackView } from "../api/fretboardTrainerApi";

interface ExerciseFeedbackBannerProps {
  feedback: AnswerFeedbackView | null;
  isLastQuestion: boolean;
  submitting: boolean;
  onNext: () => void;
}

export function ExerciseFeedbackBanner({
  feedback,
  isLastQuestion,
  submitting,
  onNext,
}: ExerciseFeedbackBannerProps) {
  return (
    <div className="flex min-h-[3.25rem] flex-wrap items-center justify-between gap-3 rounded-lg border border-border bg-surface px-4 py-2.5">
      {feedback ? (
        <>
          <div role="status" className="flex flex-wrap items-center gap-2 text-sm">
            <span
              className={`rounded border px-2 py-0.5 text-xs font-semibold ${
                feedback.isCorrect
                  ? "border-brand-teal bg-brand-teal/25 text-text-primary"
                  : "border-brand-crimson bg-brand-crimson/20 text-text-primary"
              }`}
            >
              {feedback.isCorrect ? "✓ Correct" : "× Incorrect"}
            </span>
            <span className="text-text-primary">{feedback.explanation}</span>
          </div>
          <button
            type="button"
            disabled={submitting}
            onClick={onNext}
            className="shrink-0 rounded-md border border-brand-orange bg-elevated px-4 py-1.5 text-sm font-medium text-text-primary hover:bg-brand-teal/40"
          >
            {isLastQuestion ? "Finish Session" : "Next Question"}
          </button>
        </>
      ) : (
        <span className="text-xs text-text-muted">
          Select your answer and submit to check immediately.
        </span>
      )}
    </div>
  );
}
