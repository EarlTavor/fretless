interface PositionConnectionLegendProps {
  primaryLabel: string;
  adjacentLabel: string;
  primaryOnlyCount: number;
  adjacentOnlyCount: number;
  sharedCount: number;
  onPrevPair: () => void;
  onNextPair: () => void;
  onOpenFullFretboard: () => void;
}

export function PositionConnectionLegend({
  primaryLabel,
  adjacentLabel,
  primaryOnlyCount,
  adjacentOnlyCount,
  sharedCount,
  onPrevPair,
  onNextPair,
  onOpenFullFretboard,
}: PositionConnectionLegendProps) {
  return (
    <div className="flex flex-wrap items-center justify-between gap-3 rounded-lg border border-border bg-surface px-4 py-2.5">
      <div className="flex flex-wrap items-center gap-4 text-xs">
        <div className="flex items-center gap-1.5">
          <span
            aria-hidden="true"
            className="inline-block h-3.5 w-3.5 rounded-full border border-border bg-brand-teal"
          />
          <span className="text-text-secondary">
            {primaryLabel}{" "}
            <span className="font-mono text-text-primary">
              ({primaryOnlyCount})
            </span>
          </span>
        </div>

        <div className="flex items-center gap-1.5">
          <span
            aria-hidden="true"
            className="inline-block h-3.5 w-3.5 rounded-full border-2 border-brand-burnt bg-elevated"
          />
          <span className="text-text-secondary">
            {adjacentLabel}{" "}
            <span className="font-mono text-text-primary">
              ({adjacentOnlyCount})
            </span>
          </span>
        </div>

        <div className="flex items-center gap-1.5">
          <span
            aria-hidden="true"
            className="inline-block h-3 w-3 rotate-45 rounded-[2px] border-2 border-brand-teal bg-brand-orange"
          />
          <span className="font-medium text-text-primary">
            Shared Overlap{" "}
            <span className="font-mono text-brand-orange">({sharedCount})</span>
          </span>
        </div>
      </div>

      <div className="flex flex-wrap items-center gap-2">
        <button
          type="button"
          onClick={onPrevPair}
          className="rounded-md border border-border bg-elevated px-2.5 py-1 text-xs font-medium text-text-secondary transition-colors hover:text-text-primary"
        >
          Prev Pair
        </button>
        <button
          type="button"
          onClick={onNextPair}
          className="rounded-md border border-border bg-elevated px-2.5 py-1 text-xs font-medium text-text-secondary transition-colors hover:text-text-primary"
        >
          Next Pair
        </button>
        <button
          type="button"
          onClick={onOpenFullFretboard}
          className="rounded-md border border-brand-orange bg-brand-teal px-3 py-1 text-xs font-medium text-text-primary transition-colors hover:bg-brand-teal/85"
        >
          Open in Full Fretboard
        </button>
      </div>
    </div>
  );
}
