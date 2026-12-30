import { describe, expect, it } from "vitest";
import {
  DEFAULT_ZOOM,
  MAX_ZOOM,
  MIN_ZOOM,
  ZOOM_STEP,
  clampZoom,
  computeFocusScrollLeft,
  computeFretboardLayout,
  fretRangeBounds,
  packPositionLanes,
} from "./geometry";
import type { FretboardPositionView } from "./types";

function makePos(index: number, min: number, max: number): FretboardPositionView {
  return {
    index,
    label: `Position ${index}`,
    fretRange: { min, max },
    octaveVariants: [],
    locations: [],
  };
}

describe("fretboard geometry", () => {
  it("clamps zoom levels cleanly within supported bounds", () => {
    expect(DEFAULT_ZOOM).toBe(1);
    expect(ZOOM_STEP).toBe(0.25);
    expect(clampZoom(0.2)).toBe(MIN_ZOOM);
    expect(clampZoom(3.5)).toBe(MAX_ZOOM);
    expect(clampZoom(1.25)).toBe(1.25);
    expect(clampZoom(Number.NaN)).toBe(DEFAULT_ZOOM);
  });

  it("computes monotonic fret coordinates and readable minimum widths for 12, 22, and 24 frets", () => {
    for (const fretCount of [12, 22, 24]) {
      const layout = computeFretboardLayout({
        stringCount: 6,
        fretCount,
        zoomLevel: MIN_ZOOM,
        bracketLaneCount: 2,
      });

      expect(layout.fretX(0)).toBeGreaterThanOrEqual(0);
      expect(layout.nutX).toBeGreaterThan(layout.fretX(0));
      expect(layout.noteRadius).toBeGreaterThanOrEqual(11);

      let prevX = layout.nutX;
      for (let fret = 1; fret <= fretCount; fret++) {
        const nextX = layout.fretX(fret);
        expect(nextX).toBeGreaterThan(prevX);
        expect(nextX - prevX).toBeGreaterThanOrEqual(layout.noteRadius * 2 + 4);
        const center = layout.fretCenterX(fret);
        expect(center).toBeGreaterThan(prevX);
        expect(center).toBeLessThan(nextX);
        prevX = nextX;
      }

      for (let row = 0; row < 5; row++) {
        expect(layout.stringY(row + 1)).toBeGreaterThan(layout.stringY(row));
      }

      expect(layout.totalWidth).toBeGreaterThan(layout.fretX(fretCount));
      expect(layout.totalHeight).toBeGreaterThan(layout.neckBottomY);
    }
  });

  it("packs overlapping position brackets into zero-overlap lanes", () => {
    const positions = [
      makePos(1, 5, 8),
      makePos(2, 7, 10),
      makePos(3, 9, 13),
      makePos(4, 12, 15),
      makePos(5, 14, 17),
    ];

    const packed = packPositionLanes(positions);
    expect(packed).toHaveLength(positions.length);

    for (let i = 0; i < packed.length; i++) {
      for (let j = i + 1; j < packed.length; j++) {
        const a = packed[i];
        const b = packed[j];
        if (!a || !b || a.laneIndex !== b.laneIndex) {
          continue;
        }
        const disjoint =
          a.position.fretRange.max < b.position.fretRange.min ||
          b.position.fretRange.max < a.position.fretRange.min;
        expect(disjoint).toBe(true);
      }
    }
  });

  it("centers focus range scrollLeft clamped within [0, maxScroll]", () => {
    const layout = computeFretboardLayout({
      stringCount: 6,
      fretCount: 22,
      zoomLevel: 1.0,
      bracketLaneCount: 0,
    });

    const containerWidth = 700;
    const maxScroll = Math.max(0, layout.totalWidth - containerWidth);
    const leftLow = computeFocusScrollLeft({ min: 0, max: 3 }, containerWidth, layout);
    const leftMid = computeFocusScrollLeft({ min: 8, max: 13 }, containerWidth, layout);
    const leftHigh = computeFocusScrollLeft({ min: 19, max: 22 }, containerWidth, layout);

    expect(leftLow).toBe(0);
    expect(leftMid).toBeGreaterThan(0);
    expect(leftMid).toBeLessThan(maxScroll);
    expect(leftHigh).toBe(maxScroll);
  });

  it("computes exact fretRangeBounds starting at the nut for fret 1 without including open strings", () => {
    const layout = computeFretboardLayout({
      stringCount: 6,
      fretCount: 22,
      zoomLevel: 1.0,
      bracketLaneCount: 0,
    });

    expect(fretRangeBounds({ min: 0, max: 3 }, layout)).toEqual({
      startX: layout.fretX(0),
      endX: layout.fretX(3),
    });
    expect(fretRangeBounds({ min: 1, max: 4 }, layout)).toEqual({
      startX: layout.nutX,
      endX: layout.fretX(4),
    });
    expect(fretRangeBounds({ min: 2, max: 5 }, layout)).toEqual({
      startX: layout.fretX(1),
      endX: layout.fretX(5),
    });
    expect(fretRangeBounds({ min: 0, max: 0 }, layout)).toEqual({
      startX: layout.fretX(0),
      endX: layout.nutX - layout.nutWidth,
    });
  });
});
