import { memo } from "react";
import { STICKY_LABEL_WIDTH, type FretboardLayout } from "./geometry";
import type { FretboardStringView } from "./types";

interface FretboardStringLabelsProps {
  strings: readonly FretboardStringView[];
  layout: FretboardLayout;
}

export const FretboardStringLabels = memo(function FretboardStringLabels({
  strings,
  layout,
}: FretboardStringLabelsProps) {
  return (
    <div
      data-testid="fretboard-string-labels"
      aria-label="String labels"
      className="sticky left-0 z-10 shrink-0 border-r border-border bg-surface"
      style={{ width: STICKY_LABEL_WIDTH, height: layout.totalHeight }}
    >
      <svg
        width={STICKY_LABEL_WIDTH}
        height={layout.totalHeight}
        viewBox={`0 0 ${STICKY_LABEL_WIDTH} ${layout.totalHeight}`}
        aria-hidden="true"
      >
        {strings.map((spec, rowIdx) => (
          <text
            key={spec.number}
            x={STICKY_LABEL_WIDTH / 2}
            y={layout.stringY(rowIdx) + 4}
            textAnchor="middle"
            fontSize={12.5}
            fontWeight={600}
            fill="var(--color-text-secondary)"
          >
            {spec.label}
          </text>
        ))}
      </svg>
    </div>
  );
});
