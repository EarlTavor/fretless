import { useCallback, useMemo, useState } from "react";
import { FretboardDetectedLayer } from "./FretboardDetectedLayer";
import { FretboardInteractiveGridLayer } from "./FretboardInteractiveGridLayer";
import { FretboardNeckLayer } from "./FretboardNeckLayer";
import { FretboardNotesLayer } from "./FretboardNotesLayer";
import { FretboardPositionLayer } from "./FretboardPositionLayer";
import { FretboardStringLabels } from "./FretboardStringLabels";
import { FretboardViewport } from "./FretboardViewport";
import { computeFretboardLayout, packPositionLanes } from "./geometry";
import type { FretboardNoteView, FretboardProps } from "./types";

interface TooltipState {
  note: FretboardNoteView;
  x: number;
  y: number;
}

export function Fretboard({
  strings,
  fretCount,
  inlayFrets,
  notes,
  positions,
  viewMode,
  labelMode,
  activePosition,
  viewportFocusRange,
  showPositionBoundaries,
  emphasizeRoots,
  zoomLevel,
  selectedLocations,
  detectedLocations,
  interactiveGrid = false,
  activeFretRange,
  activeStringRange,
  suppressAnswerHints = false,
  onNoteClick,
  onClearSelection,
  onPositionSelect,
}: FretboardProps) {
  const [tooltip, setTooltip] = useState<TooltipState | null>(null);

  const showBrackets =
    viewMode === "full" && showPositionBoundaries && positions.length > 0;

  const packedPositions = useMemo(
    () => (showBrackets ? packPositionLanes(positions) : []),
    [showBrackets, positions]
  );

  const bracketLaneCount = useMemo(
    () =>
      packedPositions.reduce(
        (maxLane, entry) => Math.max(maxLane, entry.laneIndex + 1),
        0
      ),
    [packedPositions]
  );

  const layout = useMemo(
    () =>
      computeFretboardLayout({
        stringCount: strings.length,
        fretCount,
        zoomLevel,
        bracketLaneCount,
      }),
    [strings.length, fretCount, zoomLevel, bracketLaneCount]
  );

  const stringRowByNumber = useMemo(() => {
    const map = new Map<number, number>();
    strings.forEach((s, idx) => {
      map.set(s.number, idx);
    });
    return map;
  }, [strings]);

  const selectedKeySet = useMemo(() => {
    const set = new Set<string>();
    for (const loc of selectedLocations) {
      set.add(`${loc.stringNumber}:${loc.fret}`);
    }
    return set;
  }, [selectedLocations]);

  const occupiedKeySet = useMemo(() => {
    const set = new Set<string>();
    for (const n of notes) {
      set.add(`${n.stringNumber}:${n.fret}`);
    }
    return set;
  }, [notes]);

  const handleNoteHover = useCallback(
    (note: FretboardNoteView | null, x: number, y: number) => {
      if (!note || suppressAnswerHints) {
        setTooltip(null);
        return;
      }
      setTooltip({ note, x, y });
    },
    [suppressAnswerHints]
  );

  return (
    <FretboardViewport
      viewMode={viewMode}
      activePosition={activePosition}
      viewportFocusRange={viewportFocusRange}
      zoomLevel={zoomLevel}
      layout={layout}
    >
      <FretboardStringLabels strings={strings} layout={layout} />

      <div className="relative shrink-0" style={{ width: layout.totalWidth, height: layout.totalHeight }}>
        <svg
          width={layout.totalWidth}
          height={layout.totalHeight}
          viewBox={`0 0 ${layout.totalWidth} ${layout.totalHeight}`}
          role="img"
          aria-label={`Guitar fretboard with ${strings.length} strings and ${fretCount} frets`}
          className="block"
        >
          <FretboardNeckLayer
            layout={layout}
            stringCount={strings.length}
            inlayFrets={inlayFrets}
            activeFretRange={activeFretRange}
            activeStringRange={activeStringRange}
            stringRowByNumber={stringRowByNumber}
          />
          <FretboardPositionLayer
            layout={layout}
            packedPositions={packedPositions}
            activePosition={activePosition}
            visible={showBrackets}
            onPositionSelect={onPositionSelect}
          />
          <FretboardInteractiveGridLayer
            layout={layout}
            strings={strings}
            stringRowByNumber={stringRowByNumber}
            activeFretRange={activeFretRange}
            activeStringRange={activeStringRange}
            selectedKeySet={selectedKeySet}
            occupiedKeySet={occupiedKeySet}
            visible={interactiveGrid}
            onNoteClick={onNoteClick}
            onClearSelection={onClearSelection}
          />
          <FretboardNotesLayer
            layout={layout}
            notes={notes}
            stringRowByNumber={stringRowByNumber}
            labelMode={labelMode}
            emphasizeRoots={emphasizeRoots}
            selectedKeySet={selectedKeySet}
            suppressAnswerHints={suppressAnswerHints}
            onNoteClick={onNoteClick}
            onClearSelection={onClearSelection}
            onNoteHover={handleNoteHover}
          />
          <FretboardDetectedLayer
            layout={layout}
            stringRowByNumber={stringRowByNumber}
            detectedLocations={detectedLocations}
          />
        </svg>

        {tooltip && !suppressAnswerHints ? (
          <div
            role="tooltip"
            className="pointer-events-none absolute z-20 -translate-x-1/2 -translate-y-full rounded-md border border-border bg-elevated px-2.5 py-1.5 text-xs text-text-primary shadow-md"
            style={{
              left: tooltip.x,
              top: Math.max(4, tooltip.y - 6),
            }}
          >
            <div className="font-semibold">
              {tooltip.note.noteName}
              {tooltip.note.octave}
              {tooltip.note.degree ? ` · Degree ${tooltip.note.degree}` : ""}
            </div>
            <div className="text-text-secondary">
              String {tooltip.note.stringNumber} · Fret {tooltip.note.fret}
            </div>
          </div>
        ) : null}
      </div>
    </FretboardViewport>
  );
}
