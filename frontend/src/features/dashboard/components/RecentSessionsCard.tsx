import { Card } from "@shared/ui/Card";
import type { SessionSummaryDTO } from "../api/dashboardApi";
import { formatDuration } from "./StatsOverviewRow";

interface RecentSessionsCardProps {
  sessions: readonly SessionSummaryDTO[];
  onPracticeAgain: (sess: SessionSummaryDTO) => void;
  onStartTrainer: () => void;
}

const CATEGORY_LABELS: Readonly<Record<string, string>> = {
  note_id: "Note ID",
  find_note: "Find the Note",
  scale_id: "Scale ID",
  degree_id: "Scale Degree ID",
};

const MODULE_LABELS: Readonly<Record<string, string>> = {
  pattern_trainer: "Pattern Trainer",
  fretboard_trainer: "Fretboard Trainer",
};

export function RecentSessionsCard({
  sessions,
  onPracticeAgain,
  onStartTrainer,
}: RecentSessionsCardProps) {
  return (
    <Card title="Recent Practice Sessions">
      {sessions.length === 0 ? (
        <div className="flex flex-col items-start gap-3">
          <p className="text-sm text-text-secondary">
            No completed practice sessions yet.
          </p>
          <button
            type="button"
            onClick={onStartTrainer}
            className="rounded-md border border-border bg-elevated px-3 py-1.5 text-xs font-medium text-text-primary hover:border-brand-orange/70"
          >
            Start Fretboard Trainer
          </button>
        </div>
      ) : (
        <ul className="divide-y divide-border">
          {sessions.map((sess) => {
            const catLabel = CATEGORY_LABELS[sess.category] ?? sess.category;
            const modLabel = MODULE_LABELS[sess.module] ?? sess.module;
            const pct =
              sess.totalQuestions > 0
                ? `${Math.round(sess.accuracy * 100)}%`
                : "—";
            return (
              <li
                key={sess.id}
                className="flex flex-wrap items-center justify-between gap-3 py-2.5 first:pt-0 last:pb-0"
              >
                <div className="min-w-0">
                  <div className="text-sm font-medium text-text-primary">
                    {catLabel}
                    {sess.scaleName ? ` · ${sess.rootKey} ${sess.scaleName}` : ""}
                  </div>
                  <div className="text-xs text-text-secondary">
                    {modLabel} ·{" "}
                    <span className="font-mono">
                      {sess.correctCount}/{sess.totalQuestions} ({pct}) ·{" "}
                      {formatDuration(sess.durationSec)}
                    </span>
                  </div>
                </div>
                <button
                  type="button"
                  onClick={() => onPracticeAgain(sess)}
                  className="shrink-0 rounded-md border border-border bg-elevated px-3 py-1 text-xs font-medium text-text-primary hover:border-brand-orange"
                >
                  Practice Again
                </button>
              </li>
            );
          })}
        </ul>
      )}
    </Card>
  );
}
