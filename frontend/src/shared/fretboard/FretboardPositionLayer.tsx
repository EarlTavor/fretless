import { memo } from "react";
import {
  BRACKET_LANE_HEIGHT,
  BRACKET_TOP_PADDING,
  type FretboardLayout,
  type PackedPositionLane,
  fretRangeBounds,
} from "./geometry";
import type { FretboardPositionView } from "./types";

function formatBracketLabel(position: FretboardPositionView): string {
  if (position.label.startsWith("Position ")) {
    return `Pos ${position.index}`;
  }
  if (position.label.startsWith("Pattern ")) {
    return `Pat ${position.index}`;
  }
  return position.label;
}

interface FretboardPositionLayerProps {
  layout: FretboardLayout;
  packedPositions: readonly PackedPositionLane[];
  activePosition: number;
  visible: boolean;
  onPositionSelect?: (index: number) => void;
}

export const FretboardPositionLayer = memo(function FretboardPositionLayer({
  layout,
  packedPositions,
  activePosition,
  visible,
  onPositionSelect,
}: FretboardPositionLayerProps) {
  if (!visible || packedPositions.length === 0) {
    return <g data-testid="fretboard-position-layer" />;
  }

  const activeEntry = packedPositions.find(
    (entry) => entry.position.index === activePosition
  );
  const neckHeight = layout.neckBottomY - layout.neckTopY;

  return (
    <g data-testid="fretboard-position-layer">
      {/* Subtle vertical tint band for selected position canonical range */}
      {activeEntry ? (() => {
        const { startX, endX } = fretRangeBounds(
          activeEntry.position.fretRange,
          layout
        );
        return (
          <rect
            data-testid={`position-tint-${activeEntry.position.index}`}
            x={startX}
            y={layout.neckTopY}
            width={Math.max(4, endX - startX)}
            height={neckHeight}
            fill="var(--color-brand-teal)"
            opacity={0.18}
            pointerEvents="none"
          />
        );
      })() : null}

      {/* Dashed secondary brackets for selected position octave variants */}
      {activeEntry?.position.octaveVariants.map((variant, idx) => {
        const { startX, endX } = fretRangeBounds(variant, layout);
        const y = layout.neckTopY - 6;
        return (
          <g key={`octave-${activeEntry.position.index}-${idx}`}>
            <rect
              data-testid={`position-octave-${activeEntry.position.index}-${idx}`}
              x={startX + 1}
              y={layout.neckTopY}
              width={Math.max(4, endX - startX - 2)}
              height={neckHeight}
              fill="none"
              stroke="var(--color-brand-burnt)"
              strokeWidth={1.25}
              strokeDasharray="5 4"
              opacity={0.65}
              pointerEvents="none"
            />
            <line
              x1={startX + 2}
              y1={y}
              x2={endX - 2}
              y2={y}
              stroke="var(--color-brand-burnt)"
              strokeWidth={1.5}
              strokeDasharray="4 3"
              opacity={0.85}
            />
          </g>
        );
      })}

      {/* Numbered position bracket lanes */}
      {packedPositions.map(({ position, laneIndex }) => {
        const { startX, endX } = fretRangeBounds(position.fretRange, layout);
        const isActive = position.index === activePosition;
        const y = BRACKET_TOP_PADDING + laneIndex * BRACKET_LANE_HEIGHT;
        const width = Math.max(24, endX - startX - 4);
        const x = startX + 2;

        return (
          <g
            key={`bracket-${position.index}`}
            role="button"
            tabIndex={0}
            aria-label={`Select ${position.label} (frets ${position.fretRange.min}–${position.fretRange.max})`}
            aria-pressed={isActive}
            data-testid={`position-bracket-${position.index}`}
            className="cursor-pointer focus:outline-none"
            onClick={() => onPositionSelect?.(position.index)}
            onKeyDown={(e) => {
              if (e.key === "Enter" || e.key === " ") {
                e.preventDefault();
                onPositionSelect?.(position.index);
              }
            }}
          >
            <rect
              x={x}
              y={y}
              width={width}
              height={17}
              rx={4}
              fill={
                isActive ? "var(--color-brand-teal)" : "var(--color-elevated)"
              }
              stroke={
                isActive ? "var(--color-brand-orange)" : "var(--color-border)"
              }
              strokeWidth={isActive ? 1.5 : 1}
            />
            <text
              x={x + width / 2}
              y={y + 12}
              textAnchor="middle"
              fontSize={10.5}
              fontWeight={600}
              fill={
                isActive
                  ? "var(--color-text-primary)"
                  : "var(--color-text-secondary)"
              }
            >
              {formatBracketLabel(position)}
            </text>
          </g>
        );
      })}
    </g>
  );
});
