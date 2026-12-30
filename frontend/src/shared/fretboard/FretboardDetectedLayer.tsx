import { memo } from "react";
import type { FretboardLayout } from "./geometry";
import type { DetectedFretMarker } from "./types";

interface FretboardDetectedLayerProps {
  layout: FretboardLayout;
  stringRowByNumber: ReadonlyMap<number, number>;
  detectedLocations?: readonly DetectedFretMarker[];
}

export const FretboardDetectedLayer = memo(function FretboardDetectedLayer({
  layout,
  stringRowByNumber,
  detectedLocations,
}: FretboardDetectedLayerProps) {
  if (!detectedLocations || detectedLocations.length === 0) {
    return <g data-testid="fretboard-detected-layer" pointerEvents="none" />;
  }

  return (
    <g data-testid="fretboard-detected-layer" pointerEvents="none">
      {detectedLocations.map((marker) => {
        const row = stringRowByNumber.get(marker.stringNumber);
        if (row === undefined) {
          return null;
        }
        const cx = layout.fretCenterX(marker.fret);
        const cy = layout.stringY(row);
        const stroke = marker.inScale === false
          ? "var(--color-brand-crimson)"
          : marker.isRoot
            ? "var(--color-brand-orange)"
            : "var(--color-brand-burnt)";

        return (
          <circle
            key={`detected-${marker.stringNumber}-${marker.fret}`}
            data-testid={`detected-marker-${marker.stringNumber}-${marker.fret}`}
            cx={cx}
            cy={cy}
            r={layout.noteRadius + 6}
            fill="none"
            stroke={stroke}
            strokeWidth={2.5}
          />
        );
      })}
    </g>
  );
});
