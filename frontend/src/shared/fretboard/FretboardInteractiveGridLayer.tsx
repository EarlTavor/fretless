import { memo } from "react";
import type { FretboardLayout } from "./geometry";
import type {
  FretLocationView,
  FretRangeView,
  FretboardStringView,
  StringRangeView,
} from "./types";

interface FretboardInteractiveGridLayerProps {
  layout: FretboardLayout;
  strings: readonly FretboardStringView[];
  stringRowByNumber: ReadonlyMap<number, number>;
  activeFretRange?: FretRangeView;
  activeStringRange?: StringRangeView;
  selectedKeySet: ReadonlySet<string>;
  occupiedKeySet: ReadonlySet<string>;
  visible: boolean;
  onNoteClick?: (loc: FretLocationView) => void;
  onClearSelection?: () => void;
}

function keyOf(stringNumber: number, fret: number): string {
  return `${stringNumber}:${fret}`;
}

export const FretboardInteractiveGridLayer = memo(
  function FretboardInteractiveGridLayer({
    layout,
    strings,
    stringRowByNumber,
    activeFretRange,
    activeStringRange,
    selectedKeySet,
    occupiedKeySet,
    visible,
    onNoteClick,
    onClearSelection,
  }: FretboardInteractiveGridLayerProps) {
    if (!visible) {
      return <g data-testid="fretboard-interactive-grid-layer" />;
    }

    const minFret = activeFretRange ? Math.max(0, activeFretRange.min) : 0;
    const maxFret = activeFretRange
      ? Math.min(layout.fretCount, activeFretRange.max)
      : layout.fretCount;
    const minStr = activeStringRange ? Math.max(1, activeStringRange.min) : 1;
    const maxStr = activeStringRange
      ? Math.min(strings.length, activeStringRange.max)
      : strings.length;

    const cells: { stringNumber: number; fret: number; cx: number; cy: number; width: number; height: number }[] = [];
    for (const spec of strings) {
      if (spec.number < minStr || spec.number > maxStr) {
        continue;
      }
      const row = stringRowByNumber.get(spec.number);
      if (row === undefined) {
        continue;
      }
      const cy = layout.stringY(row);
      for (let fret = minFret; fret <= maxFret; fret++) {
        if (occupiedKeySet.has(keyOf(spec.number, fret))) {
          continue;
        }
        const left = fret === 0 ? layout.fretX(0) : fret === 1 ? layout.nutX : layout.fretX(fret - 1);
        const right = fret === 0 ? layout.nutX - layout.nutWidth : layout.fretX(fret);
        cells.push({
          stringNumber: spec.number,
          fret,
          cx: layout.fretCenterX(fret),
          cy,
          width: Math.max(20, right - left),
          height: layout.stringSpacing,
        });
      }
    }

    return (
      <g data-testid="fretboard-interactive-grid-layer">
        {cells.map((cell) => {
          const k = keyOf(cell.stringNumber, cell.fret);
          const isSelected = selectedKeySet.has(k);
          return (
            <g
              key={k}
              role="button"
              tabIndex={0}
              aria-label={`String ${cell.stringNumber}, Fret ${cell.fret}`}
              aria-pressed={isSelected}
              data-testid={`grid-cell-${cell.stringNumber}-${cell.fret}`}
              className="cursor-pointer focus:outline-none"
              onClick={() =>
                onNoteClick?.({
                  stringNumber: cell.stringNumber,
                  fret: cell.fret,
                })
              }
              onKeyDown={(e) => {
                if (e.key === "Enter" || e.key === " ") {
                  e.preventDefault();
                  onNoteClick?.({
                    stringNumber: cell.stringNumber,
                    fret: cell.fret,
                  });
                } else if (e.key === "Escape") {
                  e.preventDefault();
                  onClearSelection?.();
                }
              }}
            >
              <rect
                x={cell.cx - cell.width / 2}
                y={cell.cy - cell.height / 2}
                width={cell.width}
                height={cell.height}
                fill="transparent"
              />
              {isSelected ? (
                <circle
                  cx={cell.cx}
                  cy={cell.cy}
                  r={layout.noteRadius}
                  fill="var(--color-brand-teal)"
                  stroke="var(--color-brand-orange)"
                  strokeWidth={2}
                />
              ) : (
                <circle
                  cx={cell.cx}
                  cy={cell.cy}
                  r={4}
                  fill="var(--color-border)"
                  opacity={0.45}
                />
              )}
            </g>
          );
        })}
      </g>
    );
  }
);
