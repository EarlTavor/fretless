import { Card } from "@shared/ui/Card";
import type { DashboardRecentScaleDTO } from "../api/dashboardApi";

interface RecentScalesCardProps {
  scales: readonly DashboardRecentScaleDTO[];
  onResume: (item: DashboardRecentScaleDTO) => void;
  onExplore: () => void;
}

export function RecentScalesCard({
  scales,
  onResume,
  onExplore,
}: RecentScalesCardProps) {
  return (
    <Card title="Recently Studied Scales">
      {scales.length === 0 ? (
        <div className="flex flex-col items-start gap-3">
          <p className="text-sm text-text-secondary">
            No recently studied scales yet.
          </p>
          <button
            type="button"
            onClick={onExplore}
            className="rounded-md border border-border bg-elevated px-3 py-1.5 text-xs font-medium text-text-primary hover:border-brand-orange/70"
          >
            Open Scale Explorer
          </button>
        </div>
      ) : (
        <ul className="divide-y divide-border">
          {scales.map((item) => (
            <li
              key={`${item.scaleId}-${item.rootKey}-${item.teachingSystemId}`}
              className="flex items-center justify-between gap-3 py-2.5 first:pt-0 last:pb-0"
            >
              <div className="min-w-0">
                <div className="truncate text-sm font-medium text-text-primary">
                  {item.rootKey} {item.scaleName}
                </div>
                <div className="text-xs text-text-secondary">
                  {item.teachingSystemName || "Full Fretboard"}
                </div>
              </div>
              <button
                type="button"
                onClick={() => onResume(item)}
                className="shrink-0 rounded-md border border-border bg-elevated px-3 py-1 text-xs font-medium text-text-primary hover:border-brand-orange"
              >
                Resume
              </button>
            </li>
          ))}
        </ul>
      )}
    </Card>
  );
}
