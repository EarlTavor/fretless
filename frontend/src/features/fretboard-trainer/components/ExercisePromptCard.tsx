interface ExercisePromptCardProps {
  questionIndex: number;
  totalQuestions: number;
  answeredCount: number;
  correctCount: number;
  promptText: string;
  tuningName: string;
  onAbandon: () => void;
}

export function ExercisePromptCard({
  questionIndex,
  totalQuestions,
  answeredCount,
  correctCount,
  promptText,
  tuningName,
  onAbandon,
}: ExercisePromptCardProps) {
  const accuracy =
    answeredCount > 0 ? `${Math.round((correctCount / answeredCount) * 100)}%` : "—";

  return (
    <div className="flex flex-col gap-2 rounded-lg border border-border bg-surface px-4 py-3">
      <div className="flex flex-wrap items-center justify-between gap-2 text-xs text-text-secondary">
        <div className="flex flex-wrap items-center gap-3">
          <span className="font-mono text-text-primary">
            Question {questionIndex + 1} of {totalQuestions}
          </span>
          <span className="font-mono">
            Accuracy: {accuracy} ({correctCount}/{answeredCount})
          </span>
          <span className="text-text-muted">{tuningName}</span>
        </div>
        <button
          type="button"
          onClick={onAbandon}
          className="rounded-md border border-border bg-elevated px-3 py-1 text-xs font-medium text-text-secondary transition-colors hover:text-text-primary"
        >
          Abandon
        </button>
      </div>
      <p className="text-base font-semibold text-text-primary">{promptText}</p>
    </div>
  );
}
