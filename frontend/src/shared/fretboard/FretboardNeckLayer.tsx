import { memo } from "react";
import { type FretboardLayout, fretRangeBounds } from "./geometry";
import type { FretRangeView, StringRangeView } from "./types";

interface FretboardNeckLayerProps {
  layout: FretboardLayout;
  stringCount: number;
  inlayFrets: readonly number[];
  activeFretRange?: FretRangeView;
  activeStringRange?: StringRangeView;
  stringRowByNumber?: ReadonlyMap<number, number>;
}

export const FretboardNeckLayer = memo(function FretboardNeckLayer({
  layout,
  stringCount,
  inlayFrets,
  activeFretRange,
  activeStringRange,
  stringRowByNumber,
}: FretboardNeckLayerProps) {
  const neckHeight = layout.neckBottomY - layout.neckTopY;
  const midY = (layout.neckTopY + layout.neckBottomY) / 2;
  const nutLeft = layout.nutX - layout.nutWidth;
  const neckWidth = layout.fretX(layout.fretCount) - nutLeft;

  return (
    <g data-testid="fretboard-neck-layer" aria-hidden="true">
      {/* Fretboard wood surface */}
      <rect
        x={nutLeft}
        y={layout.neckTopY}
        width={neckWidth}
        height={neckHeight}
        rx={4}
        fill="var(--color-surface)"
        stroke="var(--color-border)"
        strokeWidth={1}
      />

      {/* Open string column backdrop */}
      <rect
        x={layout.fretX(0)}
        y={layout.neckTopY}
        width={layout.openColumnWidth}
        height={neckHeight}
        fill="var(--color-bg)"
        opacity={0.45}
      />

      {/* Standard dot inlays */}
      {inlayFrets.map((fret) => {
        if (fret < 1 || fret > layout.fretCount) {
          return null;
        }
        const cx = layout.fretCenterX(fret);
        const isDouble = fret === 12 || fret === 24;
        if (isDouble) {
          const offset = Math.max(16, layout.stringSpacing * 1.15);
          return (
            <g key={`inlay-${fret}`}>
              <circle
                data-testid={`inlay-dot-${fret}-top`}
                cx={cx}
                cy={midY - offset}
                r={5}
                fill="var(--color-border)"
                opacity={0.75}
              />
              <circle
                data-testid={`inlay-dot-${fret}-bottom`}
                cx={cx}
                cy={midY + offset}
                r={5}
                fill="var(--color-border)"
                opacity={0.75}
              />
            </g>
          );
        }
        return (
          <circle
            key={`inlay-${fret}`}
            data-testid={`inlay-dot-${fret}-mid`}
            cx={cx}
            cy={midY}
            r={5}
            fill="var(--color-border)"
            opacity={0.75}
          />
        );
      })}

      {/* Fret wires */}
      {Array.from({ length: layout.fretCount }, (_, idx) => {
        const fret = idx + 1;
        const x = layout.fretX(fret);
        return (
          <line
            key={`fret-wire-${fret}`}
            x1={x}
            y1={layout.neckTopY}
            x2={x}
            y2={layout.neckBottomY}
            stroke="var(--color-border)"
            strokeWidth={fret === layout.fretCount ? 2 : 1.5}
          />
        );
      })}

      {/* Thick nut separating fret 0 from fret 1 */}
      <rect
        x={nutLeft}
        y={layout.neckTopY}
        width={layout.nutWidth}
        height={neckHeight}
        fill="var(--color-text-secondary)"
        opacity={0.8}
      />

      {/* Graduated horizontal strings (top = thinnest, bottom = thickest) */}
      {Array.from({ length: stringCount }, (_, rowIdx) => {
        const y = layout.stringY(rowIdx);
        const thickness = 1 + (rowIdx / Math.max(1, stringCount - 1)) * 1.4;
        return (
          <line
            key={`string-line-${rowIdx}`}
            x1={layout.fretX(0)}
            y1={y}
            x2={layout.fretX(layout.fretCount)}
            y2={y}
            stroke="var(--color-text-muted)"
            strokeWidth={thickness}
            opacity={0.65}
          />
        );
      })}

      {/* Bottom fret number rail */}
      {Array.from({ length: layout.fretCount + 1 }, (_, fret) => {
        const isInlay = inlayFrets.includes(fret);
        return (
          <text
            key={`fret-num-${fret}`}
            x={layout.fretCenterX(fret)}
            y={layout.neckBottomY + 18}
            textAnchor="middle"
            fontSize={isInlay ? 12 : 11}
            fontWeight={isInlay ? 600 : 400}
            fill={
              isInlay
                ? "var(--color-text-secondary)"
                : "var(--color-text-muted)"
            }
          >
            {fret}
          </text>
        );
      })}

      {/* Optional active drill range frame */}
      {activeFretRange && activeStringRange && stringRowByNumber ? (() => {
        const { startX, endX } = fretRangeBounds(activeFretRange, layout);
        const rows: number[] = [];
        for (let s = activeStringRange.min; s <= activeStringRange.max; s++) {
          const r = stringRowByNumber.get(s);
          if (r !== undefined) rows.push(r);
        }
        if (rows.length === 0) return null;
        const minRow = Math.min(...rows);
        const maxRow = Math.max(...rows);
        const topY = Math.max(layout.neckTopY, layout.stringY(minRow) - layout.stringSpacing / 2);
        const bottomY = Math.min(layout.neckBottomY, layout.stringY(maxRow) + layout.stringSpacing / 2);

        return (
          <g data-testid="active-range-frame" pointerEvents="none">
            {startX > nutLeft ? (
              <rect
                x={layout.fretX(0)}
                y={layout.neckTopY}
                width={Math.max(0, startX - layout.fretX(0))}
                height={neckHeight}
                fill="var(--color-bg)"
                opacity={0.42}
              />
            ) : null}
            {endX < layout.fretX(layout.fretCount) ? (
              <rect
                x={endX}
                y={layout.neckTopY}
                width={Math.max(0, layout.fretX(layout.fretCount) - endX)}
                height={neckHeight}
                fill="var(--color-bg)"
                opacity={0.42}
              />
            ) : null}
            <rect
              x={startX}
              y={topY}
              width={Math.max(6, endX - startX)}
              height={Math.max(12, bottomY - topY)}
              rx={4}
              fill="var(--color-brand-teal)"
              fillOpacity={0.12}
              stroke="var(--color-brand-orange)"
              strokeWidth={1.25}
              strokeDasharray="4 3"
              opacity={0.85}
            />
          </g>
        );
      })() : null}
    </g>
  );
});
