import { useDashboard } from "../hooks/useDashboard";
import { CategoryAccuracyList } from "./CategoryAccuracyList";
import { QuickResumeCard } from "./QuickResumeCard";
import { RecentScalesCard } from "./RecentScalesCard";
import { RecentSessionsCard } from "./RecentSessionsCard";
import { StatsOverviewRow } from "./StatsOverviewRow";

export function DashboardView() {
  const db = useDashboard();

  if (db.status === "loading" && !db.summary) {
    return (
      <div className="mx-auto flex w-full max-w-5xl items-center justify-center p-8 text-sm text-text-secondary">
        Loading dashboard...
      </div>
    );
  }

  if (db.status === "error" || !db.summary) {
    return (
      <div className="mx-auto flex w-full max-w-5xl flex-col gap-4 p-6">
        <div
          role="alert"
          className="flex flex-col gap-3 rounded-lg border border-brand-crimson bg-brand-crimson/15 px-4 py-3 sm:flex-row sm:items-center sm:justify-between"
        >
          <span className="text-sm text-text-primary">
            {db.errorMessage ?? "Unable to load dashboard summary."}
          </span>
          <button
            type="button"
            onClick={() => void db.retry()}
            className="shrink-0 rounded-md border border-brand-crimson bg-elevated px-3 py-1.5 text-xs font-medium text-text-primary hover:bg-brand-crimson/30"
          >
            Retry
          </button>
        </div>
      </div>
    );
  }

  const s = db.summary;
  return (
    <div className="mx-auto flex w-full max-w-5xl flex-col gap-5 p-6">
      {s.quickResumeTarget ? (
        <QuickResumeCard
          target={s.quickResumeTarget}
          onResume={db.resumeQuickTarget}
        />
      ) : null}

      <StatsOverviewRow
        totalDurationSec={s.totalPracticeDurationSec}
        overallAccuracy={s.overallAccuracy}
        totalQuestionsAnswered={s.totalQuestionsAnswered}
        totalCompletedSessions={s.totalCompletedSessions}
      />

      {s.categoryAccuracies.length > 0 ? (
        <CategoryAccuracyList categories={s.categoryAccuracies} />
      ) : null}

      <div className="grid grid-cols-1 gap-5 lg:grid-cols-2">
        <RecentScalesCard
          scales={s.recentScales}
          onResume={db.resumeScale}
          onExplore={db.openScaleExplorer}
        />
        <RecentSessionsCard
          sessions={s.recentSessions}
          onPracticeAgain={db.practiceSessionAgain}
          onStartTrainer={db.openFretboardTrainer}
        />
      </div>
    </div>
  );
}
