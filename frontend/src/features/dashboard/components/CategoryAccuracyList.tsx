import { Card } from "@shared/ui/Card";
import type { CategoryAccuracyDTO } from "../api/dashboardApi";

interface CategoryAccuracyListProps {
  categories: readonly CategoryAccuracyDTO[];
}

export function CategoryAccuracyList({
  categories,
}: CategoryAccuracyListProps) {
  return (
    <Card title="Exercise Accuracy">
      <div className="flex flex-col gap-3">
        {categories.map((cat) => {
          const pct =
            cat.totalCount > 0 ? Math.round(cat.accuracy * 100) : null;
          return (
            <div key={cat.category} className="flex flex-col gap-1.5">
              <div className="flex items-center justify-between text-sm">
                <span className="font-medium text-text-primary">
                  {cat.label}
                </span>
                <span className="font-mono text-xs text-text-secondary">
                  {cat.correctCount}/{cat.totalCount}{" "}
                  <span className="text-text-primary">
                    {pct !== null ? `${pct}%` : "—"}
                  </span>
                </span>
              </div>
              <div className="h-2 w-full overflow-hidden rounded-full bg-elevated">
                <div
                  className="h-full rounded-full bg-brand-orange transition-[width]"
                  style={{ width: `${pct ?? 0}%` }}
                />
              </div>
            </div>
          );
        })}
      </div>
    </Card>
  );
}
