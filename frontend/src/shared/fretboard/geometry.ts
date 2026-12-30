import type { FretRangeView, FretboardPositionView } from "./types";

export const MIN_ZOOM = 0.75;
export const MAX_ZOOM = 2.0;
export const ZOOM_STEP = 0.25;
export const DEFAULT_ZOOM = 1.0;

export const BRACKET_LANE_HEIGHT = 22;
export const BRACKET_TOP_PADDING = 10;
export const NECK_VERTICAL_PADDING = 20;
export const FOOTER_RAIL_HEIGHT = 28;
export const STICKY_LABEL_WIDTH = 44;

export interface FretboardLayoutInput {
  stringCount: number;
  fretCount: number;
  zoomLevel: number;
  bracketLaneCount: number;
}

export interface FretboardLayout {
  stringCount: number;
  fretCount: number;
  zoomLevel: number;
  bracketLaneCount: number;
  openColumnWidth: number;
  nutWidth: number;
  nutX: number;
  stringSpacing: number;
  noteRadius: number;
  headerHeight: number;
  neckTopY: number;
  neckBottomY: number;
  totalWidth: number;
  totalHeight: number;
  fretPositions: readonly number[];
  fretX: (fret: number) => number;
  fretCenterX: (fret: number) => number;
  stringY: (rowIndex: number) => number;
}

export interface PackedPositionLane {
  position: FretboardPositionView;
  laneIndex: number;
}

export function clampZoom(zoom: number): number {
  if (!Number.isFinite(zoom)) {
    return DEFAULT_ZOOM;
  }
  const clamped = Math.min(MAX_ZOOM, Math.max(MIN_ZOOM, zoom));
  return Math.round(clamped * 100) / 100;
}

export function computeFretboardLayout(
  input: FretboardLayoutInput
): FretboardLayout {
  const stringCount = Math.max(1, input.stringCount);
  const fretCount = Math.max(1, input.fretCount);
  const zoomLevel = clampZoom(input.zoomLevel);
  const bracketLaneCount = Math.max(0, input.bracketLaneCount);

  const paddingLeft = 10;
  const paddingRight = 18;
  const openColumnWidth = Math.round(42 * Math.max(0.9, zoomLevel));
  const nutWidth = 6;
  const nutX = paddingLeft + openColumnWidth + nutWidth;
  const noteRadius = Math.max(11, Math.min(16, Math.round(13.5 * Math.sqrt(zoomLevel))));
  const minFretWidth = noteRadius * 2 + 8;

  // Mild logarithmic taper keeps low frets roomy while preserving legible upper frets.
  const baseMaxWidth = 82 * zoomLevel;
  const baseMinWidth = 42 * zoomLevel;
  const fretPositions: number[] = [nutX];
  let cursor = nutX;
  for (let fret = 1; fret <= fretCount; fret++) {
    const t = fretCount > 1 ? (fret - 1) / (fretCount - 1) : 0;
    const rawWidth = baseMaxWidth - (baseMaxWidth - baseMinWidth) * Math.pow(t, 0.8);
    cursor += Math.max(minFretWidth, rawWidth);
    fretPositions.push(cursor);
  }

  const stringSpacing = Math.round(36 * Math.max(0.9, Math.min(1.25, zoomLevel)));
  const headerHeight =
    bracketLaneCount > 0
      ? BRACKET_TOP_PADDING + bracketLaneCount * BRACKET_LANE_HEIGHT + 10
      : 16;
  const neckTopY = headerHeight;
  const neckHeight = NECK_VERTICAL_PADDING * 2 + (stringCount - 1) * stringSpacing;
  const neckBottomY = neckTopY + neckHeight;
  const totalWidth = cursor + paddingRight;
  const totalHeight = neckBottomY + FOOTER_RAIL_HEIGHT;

  const fretX = (fret: number): number => {
    if (fret <= 0) {
      return paddingLeft;
    }
    const clamped = Math.min(fretCount, Math.floor(fret));
    return fretPositions[clamped] ?? nutX;
  };

  const fretCenterX = (fret: number): number => {
    if (fret <= 0) {
      return paddingLeft + openColumnWidth / 2;
    }
    const left = fret <= 1 ? nutX : fretX(fret - 1);
    const right = fretX(fret);
    return (left + right) / 2;
  };

  const stringY = (rowIndex: number): number => {
    return neckTopY + NECK_VERTICAL_PADDING + rowIndex * stringSpacing;
  };

  return {
    stringCount,
    fretCount,
    zoomLevel,
    bracketLaneCount,
    openColumnWidth,
    nutWidth,
    nutX,
    stringSpacing,
    noteRadius,
    headerHeight,
    neckTopY,
    neckBottomY,
    totalWidth,
    totalHeight,
    fretPositions,
    fretX,
    fretCenterX,
    stringY,
  };
}

export function packPositionLanes(
  positions: readonly FretboardPositionView[]
): PackedPositionLane[] {
  const sorted = [...positions].sort((a, b) => {
    if (a.fretRange.min !== b.fretRange.min) {
      return a.fretRange.min - b.fretRange.min;
    }
    return a.index - b.index;
  });

  const laneEnds: number[] = [];
  const packed: PackedPositionLane[] = [];

  for (const position of sorted) {
    let assignedLane = laneEnds.findIndex(
      (endFret) => endFret < position.fretRange.min
    );
    if (assignedLane === -1) {
      assignedLane = laneEnds.length;
      laneEnds.push(position.fretRange.max);
    } else {
      laneEnds[assignedLane] = position.fretRange.max;
    }
    packed.push({ position, laneIndex: assignedLane });
  }

  return packed.sort((a, b) => a.position.index - b.position.index);
}

export function fretRangeBounds(
  range: FretRangeView,
  layout: FretboardLayout
): { startX: number; endX: number } {
  const startX =
    range.min <= 0
      ? layout.fretX(0)
      : range.min === 1
        ? layout.nutX
        : layout.fretX(range.min - 1);
  const endX =
    range.max <= 0 ? layout.nutX - layout.nutWidth : layout.fretX(range.max);
  return { startX, endX };
}

export function computeFocusScrollLeft(
  focusRange: FretRangeView,
  containerWidth: number,
  layout: FretboardLayout
): number {
  const maxScroll = Math.max(0, layout.totalWidth - containerWidth);
  if (maxScroll === 0 || containerWidth <= 0) {
    return 0;
  }

  const { startX, endX } = fretRangeBounds(focusRange, layout);
  const centerX = (startX + endX) / 2;
  const target = centerX - containerWidth / 2;
  return Math.max(0, Math.min(maxScroll, Math.round(target)));
}
