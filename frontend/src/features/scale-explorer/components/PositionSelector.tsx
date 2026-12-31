import type { FretboardPositionView } from "@shared/fretboard";

interface PositionSelectorProps {
  positions: readonly FretboardPositionView[];
  activePosition: number;
  onSelect: (index: number) => void;
}

export function PositionSelector({
  positions,
  activePosition,
  onSelect,
}: PositionSelectorProps) {
  if (positions.length === 0) {
    return null;
  }

  const canPrev = activePosition > 1;
  const canNext = activePosition < positions.length;

  return (
    <nav
      aria-label="Scale positions"
      className="flex flex-wrap items-center gap-2 rounded-lg border border-border bg-surface px-4 py-2.5"
    >
      <button
        type="button"
        disabled={!canPrev}
        aria-label="Previous position"
        onClick={() => onSelect(activePosition - 1)}
        className="rounded-md border border-border bg-elevated px-2.5 py-1 text-xs font-medium text-text-secondary transition-colors hover:text-text-primary disabled:cursor-not-allowed disabled:opacity-40"
      >
        Prev
      </button>

      <div className="flex flex-wrap items-center gap-1.5">
        {positions.map((pos) => {
          const isActive = pos.index === activePosition;
          return (
            <button
              key={pos.index}
              type="button"
              aria-pressed={isActive}
              onClick={() => onSelect(pos.index)}
              className={`rounded-md border px-3 py-1 text-xs font-medium transition-colors ${
                isActive
                  ? "border-brand-orange bg-brand-teal text-text-primary"
                  : "border-border bg-elevated text-text-secondary hover:border-text-muted hover:text-text-primary"
              }`}
            >
              {pos.label}{" "}
              <span className="text-[11px] opacity-80">
                ({pos.fretRange.min}–{pos.fretRange.max})
              </span>
            </button>
          );
        })}
      </div>

      <button
        type="button"
        disabled={!canNext}
        aria-label="Next position"
        onClick={() => onSelect(activePosition + 1)}
        className="rounded-md border border-border bg-elevated px-2.5 py-1 text-xs font-medium text-text-secondary transition-colors hover:text-text-primary disabled:cursor-not-allowed disabled:opacity-40"
      >
        Next
      </button>
    </nav>
  );
}
