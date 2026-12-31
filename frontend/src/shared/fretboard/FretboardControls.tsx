import { SegmentedControl } from "@shared/ui/SegmentedControl";
import { DEFAULT_ZOOM, MAX_ZOOM, MIN_ZOOM } from "./geometry";
import type { FretboardLabelMode, FretboardViewMode } from "./types";

interface FretboardControlsProps {
  viewMode: FretboardViewMode;
  labelMode: FretboardLabelMode;
  positionsAvailable: boolean;
  positionsUnavailableReason?: string;
  activePosition: number;
  activePositionLabel?: string;
  showPositionBoundaries: boolean;
  emphasizeRoots: boolean;
  zoomLevel: number;
  onViewModeChange: (mode: FretboardViewMode) => void;
  onLabelModeChange: (mode: FretboardLabelMode) => void;
  onToggleBoundaries: () => void;
  onToggleEmphasizeRoots: () => void;
  onZoomIn: () => void;
  onZoomOut: () => void;
  onResetZoom: () => void;
  onFocusPosition?: (index: number) => void;
}

export function FretboardControls({
  viewMode,
  labelMode,
  positionsAvailable,
  positionsUnavailableReason,
  activePosition,
  activePositionLabel,
  showPositionBoundaries,
  emphasizeRoots,
  zoomLevel,
  onViewModeChange,
  onLabelModeChange,
  onToggleBoundaries,
  onToggleEmphasizeRoots,
  onZoomIn,
  onZoomOut,
  onResetZoom,
  onFocusPosition,
}: FretboardControlsProps) {
  const canFocus =
    viewMode === "full" && positionsAvailable && activePosition > 0 && Boolean(onFocusPosition);

  return (
    <div className="flex flex-wrap items-end justify-between gap-3 rounded-lg border border-border bg-surface px-4 py-3">
      <div className="flex flex-wrap items-end gap-4">
        <SegmentedControl<FretboardViewMode>
          label="View Mode"
          value={viewMode}
          onChange={onViewModeChange}
          options={[
            {
              value: "position",
              label: "Position View",
              disabled: !positionsAvailable,
              title: !positionsAvailable
                ? positionsUnavailableReason
                : undefined,
            },
            { value: "full", label: "Full Fretboard" },
          ]}
        />

        <SegmentedControl<FretboardLabelMode>
          label="Labels"
          value={labelMode}
          onChange={onLabelModeChange}
          options={[
            { value: "note", label: "Note Names" },
            { value: "degree", label: "Scale Degrees" },
            { value: "hidden", label: "Hidden" },
          ]}
        />
      </div>

      <div className="flex flex-wrap items-center gap-2">
        <button
          type="button"
          aria-pressed={emphasizeRoots}
          onClick={onToggleEmphasizeRoots}
          className={`rounded-md border px-3 py-1.5 text-xs font-medium transition-colors ${
            emphasizeRoots
              ? "border-brand-orange bg-brand-orange/20 text-text-primary"
              : "border-border bg-elevated text-text-secondary hover:text-text-primary"
          }`}
        >
          Roots: {emphasizeRoots ? "On" : "Off"}
        </button>

        <button
          type="button"
          aria-pressed={showPositionBoundaries}
          disabled={!positionsAvailable}
          onClick={onToggleBoundaries}
          className={`rounded-md border px-3 py-1.5 text-xs font-medium transition-colors disabled:cursor-not-allowed disabled:opacity-50 ${
            showPositionBoundaries && positionsAvailable
              ? "border-brand-orange bg-brand-teal text-text-primary"
              : "border-border bg-elevated text-text-secondary hover:text-text-primary"
          }`}
        >
          Boundaries: {showPositionBoundaries && positionsAvailable ? "On" : "Off"}
        </button>

        {canFocus ? (
          <button
            type="button"
            onClick={() => onFocusPosition?.(activePosition)}
            className="rounded-md border border-brand-orange bg-brand-teal px-3 py-1.5 text-xs font-medium text-text-primary transition-colors hover:bg-brand-teal/80"
          >
            Focus {activePositionLabel || `Position ${activePosition}`}
          </button>
        ) : null}

        <div className="ml-1 flex items-center gap-1 rounded-md border border-border bg-bg p-1">
          <button
            type="button"
            aria-label="Zoom out"
            disabled={zoomLevel <= MIN_ZOOM}
            onClick={onZoomOut}
            className="rounded px-2 py-0.5 text-sm font-medium text-text-secondary hover:bg-elevated hover:text-text-primary disabled:cursor-not-allowed disabled:opacity-40"
          >
            -
          </button>
          <span className="min-w-[3.2rem] text-center font-mono text-xs text-text-primary">
            {Math.round(zoomLevel * 100)}%
          </span>
          <button
            type="button"
            aria-label="Zoom in"
            disabled={zoomLevel >= MAX_ZOOM}
            onClick={onZoomIn}
            className="rounded px-2 py-0.5 text-sm font-medium text-text-secondary hover:bg-elevated hover:text-text-primary disabled:cursor-not-allowed disabled:opacity-40"
          >
            +
          </button>
          <button
            type="button"
            disabled={zoomLevel === DEFAULT_ZOOM}
            onClick={onResetZoom}
            className="ml-0.5 rounded px-2 py-0.5 text-xs font-medium text-text-secondary hover:bg-elevated hover:text-text-primary disabled:cursor-not-allowed disabled:opacity-40"
          >
            Reset
          </button>
        </div>
      </div>
    </div>
  );
}
