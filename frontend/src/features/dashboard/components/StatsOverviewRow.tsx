interface StatsOverviewRowProps {
  totalDurationSec: number;
  overallAccuracy: number;
  totalQuestionsAnswered: number;
  totalCompletedSessions: number;
}

export function formatDuration(totalSeconds: number): string {
  const sec = Math.max(0, Math.floor(totalSeconds));
  const hours = Math.floor(sec / 3600);
  const mins = Math.floor((sec % 3600) / 60);
  const remSec = sec % 60;
  if (hours > 0) {
    return `${hours}h ${String(mins).padStart(2, "0")}m`;
  }
  if (mins > 0) {
    return `${mins}m ${String(remSec).padStart(2, "0")}s`;
  }
  return `${remSec}s`;
}

export function StatsOverviewRow({
  totalDurationSec,
  overallAccuracy,
  totalQuestionsAnswered,
  totalCompletedSessions,
}: StatsOverviewRowProps) {
  const accuracyText =
    totalQuestionsAnswered > 0 ? `${Math.round(overallAccuracy * 100)}%` : "—";

  return (
    <dl className="grid grid-cols-1 gap-4 sm:grid-cols-3">
      <div className="rounded-lg border border-border bg-surface p-4">
        <dt className="text-xs font-medium text-text-secondary">
          Total Practice Time
        </dt>
        <dd className="mt-1.5 font-mono text-2xl font-semibold text-text-primary">
          {formatDuration(totalDurationSec)}
        </dd>
      </div>

      <div className="rounded-lg border border-border bg-surface p-4">
        <dt className="text-xs font-medium text-text-secondary">
          Overall Accuracy
        </dt>
        <dd className="mt-1.5 font-mono text-2xl font-semibold text-brand-orange">
          {accuracyText}
        </dd>
      </div>

      <div className="rounded-lg border border-border bg-surface p-4">
        <dt className="text-xs font-medium text-text-secondary">
          Completed Sessions
        </dt>
        <dd className="mt-1.5 font-mono text-2xl font-semibold text-text-primary">
          {totalCompletedSessions}
        </dd>
      </div>
    </dl>
  );
}
