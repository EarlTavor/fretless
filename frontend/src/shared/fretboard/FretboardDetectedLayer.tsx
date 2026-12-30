import { memo } from "react";
import type { FretboardLayout } from "./geometry";
import type { DetectedFretMarker } from "./types";

interface FretboardDetectedLayerProps {
  layout: FretboardLayout;
  stringRowByNumber: ReadonlyMap<number, number>;
  detectedLocations?: readonly DetectedFretMarker[];
}

function resolveMarkerVisuals(marker: DetectedFretMarker) {
  if (marker.inScale === false) {
    return {
      ringStroke: "var(--color-brand-crimson)",
      ringDasharray: "4 2",
      fill: "var(--color-elevated)",
      textFill: "var(--color-text-primary)",
      doubleRing: false,
    };
  }
  if (marker.isRoot) {
    return {
      ringStroke: "var(--color-brand-orange)",
      ringDasharray: undefined,
      fill: "var(--color-brand-orange)",
      textFill: "var(--color-bg)",
      doubleRing: true,
    };
  }
  if (marker.inScale === true) {
    return {
      ringStroke: "var(--color-brand-burnt)",
      ringDasharray: undefined,
      fill: "var(--color-brand-teal)",
      textFill: "var(--color-text-primary)",
      doubleRing: false,
    };
  }
  return {
    ringStroke: "var(--color-brand-burnt)",
    ringDasharray: undefined,
    fill: "var(--color-elevated)",
    textFill: "var(--color-text-primary)",
    doubleRing: false,
  };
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
        const visuals = resolveMarkerVisuals(marker);
        const standalone = marker.hasUnderlyingNote === false;
        const label = marker.noteName ?? marker.degree ?? "";

        return (
          <g
            key={`detected-${marker.stringNumber}-${marker.fret}`}
            data-testid={`detected-marker-${marker.stringNumber}-${marker.fret}`}
          >
            {visuals.doubleRing ? (
              <circle
                cx={cx}
                cy={cy}
                r={layout.noteRadius + 9.5}
                fill="none"
                stroke={visuals.ringStroke}
                strokeWidth={1.5}
                opacity={0.75}
              />
            ) : null}

            <circle
              className="fretless-detected-ring"
              cx={cx}
              cy={cy}
              r={layout.noteRadius + 6}
              fill="none"
              stroke={visuals.ringStroke}
              strokeWidth={2.5}
              strokeDasharray={visuals.ringDasharray}
            />

            {standalone ? (
              <>
                <circle
                  cx={cx}
                  cy={cy}
                  r={layout.noteRadius}
                  fill={visuals.fill}
                  stroke={visuals.ringStroke}
                  strokeWidth={2}
                  strokeDasharray={visuals.ringDasharray}
                />
                {label ? (
                  <text
                    x={cx}
                    y={cy + 4}
                    textAnchor="middle"
                    fontSize={label.length > 2 ? 10 : 12.5}
                    fontWeight={700}
                    fill={visuals.textFill}
                  >
                    {label}
                  </text>
                ) : null}
              </>
            ) : null}
          </g>
        );
      })}
    </g>
  );
});
