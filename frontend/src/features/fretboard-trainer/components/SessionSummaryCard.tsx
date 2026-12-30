import { Card } from "@shared/ui/Card";
import type { SessionSummaryDTO } from "../api/fretboardTrainerApi";

interface SessionSummaryCardProps {
  summary: SessionSummaryDTO;
  onRepeat: () => void;
  onNewExercise: () => void;
  onViewDashboard: () => void;
}

export function SessionSummaryCard({
  summary,
  onRepeat,
  onNewExercise,
  onViewDashboard,
}: SessionSummaryCardProps) {
  const accuracyPct = `${Math.round(summary.accuracy * 100)}%`;

  return (
    <Card title="Session Complete">
      <div className="flex flex-col gap-5">
        <dl className="grid grid-cols-1 gap-3 sm:grid-cols-3">
          <div className="rounded-md border border-border bg-elevated p-3">
            <dt className="text-xs text-text-muted">Score</dt>
            <dd className="mt-1 font-mono text-lg font-semibold text-text-primary">
              {summary.correctCount}/{summary.totalQuestions}
            </dd>
          </div>
          <div className="rounded-md border border-border bg-elevated p-3">
            <dt className="text-xs text-text-muted">Accuracy</dt>
            <dd className="mt-1 font-mono text-lg font-semibold text-brand-orange">
              {accuracyPct}
            </dd>
          </div>
          <div className="rounded-md border border-border bg-elevated p-3">
            <dt className="text-xs text-text-muted">Duration</dt>
            <dd className="mt-1 font-mono text-lg font-semibold text-text-primary">
              {summary.durationSec}s
            </dd>
          </div>
        </dl>

        <div className="flex flex-wrap gap-2">
          <button
            type="button"
            onClick={onRepeat}
            className="rounded-md border border-brand-orange bg-brand-teal px-4 py-2 text-sm font-medium text-text-primary hover:bg-brand-teal/85"
          >
            Repeat Session
          </button>
          <button
            type="button"
            onClick={onNewExercise}
            className="rounded-md border border-border bg-elevated px-4 py-2 text-sm font-medium text-text-primary hover:border-text-muted"
          >
            New Exercise
          </button>
          <button
            type="button"
            onClick={onViewDashboard}
            className="rounded-md border border-border bg-elevated px-4 py-2 text-sm font-medium text-text-secondary hover:text-text-primary"
          >
            View Dashboard
          </button>
        </div>
      </div>
    </Card>
  );
}
