import type { QuickResumeTargetDTO } from "../api/dashboardApi";

interface QuickResumeCardProps {
  target: QuickResumeTargetDTO;
  onResume: (target: QuickResumeTargetDTO) => void;
}

export function QuickResumeCard({ target, onResume }: QuickResumeCardProps) {
  return (
    <section className="flex flex-wrap items-center justify-between gap-4 rounded-lg border border-brand-orange/60 bg-surface px-5 py-4">
      <div className="space-y-1">
        <div className="text-xs font-medium uppercase tracking-wide text-brand-orange">
          Quick Resume ·{" "}
          {target.kind === "scale" ? "Recent Scale" : "Recent Practice"}
        </div>
        <div className="text-lg font-semibold text-text-primary">
          {target.label}
        </div>
        <div className="text-xs text-text-secondary">{target.subtitle}</div>
      </div>

      <button
        type="button"
        onClick={() => onResume(target)}
        className="shrink-0 rounded-md border border-brand-orange bg-brand-teal px-4 py-2 text-sm font-semibold text-text-primary transition-colors hover:bg-brand-teal/85"
      >
        Resume
      </button>
    </section>
  );
}
