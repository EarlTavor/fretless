import { useEffect, useMemo } from "react";
import {
  Fretboard,
  FretboardControls,
} from "@shared/fretboard";
import { useNavigationStore } from "@stores/useNavigationStore";
import { useScaleSelectionStore } from "@stores/useScaleSelectionStore";
import { useSettingsStore } from "@stores/useSettingsStore";
import { KeySelector } from "./KeySelector";
import { PositionSelector } from "./PositionSelector";
import { ScaleInfoPanel } from "./ScaleInfoPanel";
import { ScaleSelector } from "./ScaleSelector";
import { SelectedNoteBar } from "./SelectedNoteBar";
import { TeachingSystemSelector } from "./TeachingSystemSelector";

export function ScaleExplorerView() {
  const settings = useSettingsStore((s) => s.settings);

  const scaleId = useScaleSelectionStore((s) => s.scaleId);
  const rootKey = useScaleSelectionStore((s) => s.rootKey);
  const teachingSystemId = useScaleSelectionStore((s) => s.teachingSystemId);
  const viewMode = useScaleSelectionStore((s) => s.viewMode);
  const selectedPosition = useScaleSelectionStore((s) => s.selectedPosition);
  const labelMode = useScaleSelectionStore((s) => s.labelMode);
  const showPositionBoundaries = useScaleSelectionStore(
    (s) => s.showPositionBoundaries
  );
  const emphasizeRoots = useScaleSelectionStore((s) => s.emphasizeRoots);
  const zoomLevel = useScaleSelectionStore((s) => s.zoomLevel);
  const selectedLocation = useScaleSelectionStore((s) => s.selectedLocation);
  const scales = useScaleSelectionStore((s) => s.scales);
  const rootKeys = useScaleSelectionStore((s) => s.rootKeys);
  const teachingSystems = useScaleSelectionStore((s) => s.teachingSystems);
  const projection = useScaleSelectionStore((s) => s.projection);
  const status = useScaleSelectionStore((s) => s.status);
  const errorMessage = useScaleSelectionStore((s) => s.errorMessage);

  const initialize = useScaleSelectionStore((s) => s.initialize);
  const applySelection = useScaleSelectionStore((s) => s.applySelection);
  const syncWithSettings = useScaleSelectionStore((s) => s.syncWithSettings);
  const setScale = useScaleSelectionStore((s) => s.setScale);
  const setRootKey = useScaleSelectionStore((s) => s.setRootKey);
  const setTeachingSystem = useScaleSelectionStore((s) => s.setTeachingSystem);
  const setViewMode = useScaleSelectionStore((s) => s.setViewMode);
  const setSelectedPosition = useScaleSelectionStore(
    (s) => s.setSelectedPosition
  );
  const focusPosition = useScaleSelectionStore((s) => s.focusPosition);
  const setLabelMode = useScaleSelectionStore((s) => s.setLabelMode);
  const togglePositionBoundaries = useScaleSelectionStore(
    (s) => s.togglePositionBoundaries
  );
  const toggleEmphasizeRoots = useScaleSelectionStore(
    (s) => s.toggleEmphasizeRoots
  );
  const zoomIn = useScaleSelectionStore((s) => s.zoomIn);
  const zoomOut = useScaleSelectionStore((s) => s.zoomOut);
  const resetZoom = useScaleSelectionStore((s) => s.resetZoom);
  const toggleSelectedLocation = useScaleSelectionStore(
    (s) => s.toggleSelectedLocation
  );
  const clearSelectedLocation = useScaleSelectionStore(
    (s) => s.clearSelectedLocation
  );
  const retry = useScaleSelectionStore((s) => s.retry);

  const consumeResumePayload = useNavigationStore(
    (s) => s.consumeResumePayload
  );

  useEffect(() => {
    const pending = consumeResumePayload();
    if (pending && pending.kind === "scale") {
      void applySelection(
        {
          scaleId: pending.scaleId,
          rootKey: pending.rootKey,
          teachingSystemId: pending.teachingSystemId,
          viewMode: pending.viewMode,
          positionIndex: pending.positionIndex,
        },
        settings
      );
      return;
    }
    if (status === "idle") {
      void initialize(settings);
    }
  }, [status, initialize, applySelection, consumeResumePayload, settings]);

  useEffect(() => {
    if (settings) {
      void syncWithSettings(settings);
    }
  }, [settings, syncWithSettings]);

  const selectedLocations = useMemo(
    () => (selectedLocation ? [selectedLocation] : []),
    [selectedLocation]
  );

  const selectedNote = useMemo(() => {
    if (!projection || !selectedLocation) {
      return null;
    }
    return (
      projection.notes.find(
        (n) =>
          n.stringNumber === selectedLocation.stringNumber &&
          n.fret === selectedLocation.fret
      ) ?? null
    );
  }, [projection, selectedLocation]);

  const positionsAvailable = projection?.positionsAvailable ?? false;

  return (
    <div className="flex h-full min-h-0 w-full flex-col gap-3 p-5">
      {/* Compact top selection bar */}
      <div className="flex flex-wrap items-end justify-between gap-4 rounded-lg border border-border bg-surface px-4 py-3">
        <div className="flex flex-wrap items-end gap-4">
          <ScaleSelector
            scales={scales}
            value={scaleId}
            disabled={scales.length === 0}
            onChange={(next) => void setScale(next)}
          />
          <KeySelector
            rootKeys={rootKeys}
            value={rootKey}
            disabled={rootKeys.length === 0}
            onChange={(next) => void setRootKey(next)}
          />
          <TeachingSystemSelector
            systems={teachingSystems}
            value={teachingSystemId}
            tuningName={projection?.tuningName ?? ""}
            disabled={teachingSystems.length === 0}
            onChange={(next) => void setTeachingSystem(next)}
          />
        </div>

        {projection ? (
          <div className="text-right">
            <div className="text-sm font-semibold text-text-primary">
              {projection.rootKey} {projection.scaleName}
            </div>
            <div className="text-xs text-text-secondary">
              {projection.scaleFormula} ·{" "}
              <span className="font-mono">{projection.referenceA4Hz} Hz</span>
            </div>
          </div>
        ) : null}
      </div>

      {/* Display controls toolbar */}
      <FretboardControls
        viewMode={viewMode}
        labelMode={labelMode}
        positionsAvailable={positionsAvailable}
        positionsUnavailableReason={projection?.positionsUnavailableReason}
        activePosition={selectedPosition}
        activePositionLabel={
          projection?.positions.find((p) => p.index === selectedPosition)?.label
        }
        showPositionBoundaries={showPositionBoundaries}
        emphasizeRoots={emphasizeRoots}
        zoomLevel={zoomLevel}
        onViewModeChange={(mode) => void setViewMode(mode)}
        onLabelModeChange={(mode) => void setLabelMode(mode)}
        onToggleBoundaries={togglePositionBoundaries}
        onToggleEmphasizeRoots={toggleEmphasizeRoots}
        onZoomIn={zoomIn}
        onZoomOut={zoomOut}
        onResetZoom={resetZoom}
        onFocusPosition={(index) => void focusPosition(index)}
      />

      {/* Dynamic position selector or tuning fallback notice */}
      {projection && positionsAvailable ? (
        <PositionSelector
          positions={projection.positions}
          activePosition={selectedPosition}
          onSelect={(index) => void setSelectedPosition(index)}
        />
      ) : null}

      {projection &&
      !positionsAvailable &&
      projection.positionsUnavailableReason ? (
        <div
          role="status"
          className="rounded-lg border border-brand-burnt/60 bg-brand-burnt/10 px-4 py-2 text-xs text-text-primary"
        >
          {projection.positionsUnavailableReason}
        </div>
      ) : null}

      {/* Error banner */}
      {status === "error" ? (
        <div
          role="alert"
          className="flex flex-col gap-3 rounded-lg border border-brand-crimson bg-brand-crimson/15 px-4 py-3 sm:flex-row sm:items-center sm:justify-between"
        >
          <span className="text-sm text-text-primary">
            {errorMessage ?? "Unable to load fretboard projection."}
          </span>
          <button
            type="button"
            onClick={() => void retry()}
            className="shrink-0 rounded-md border border-brand-crimson bg-elevated px-3 py-1.5 text-xs font-medium text-text-primary transition-colors hover:bg-brand-crimson/30"
          >
            Retry
          </button>
        </div>
      ) : null}

      {/* Dominant SVG fretboard workspace */}
      {projection ? (
        <div className="min-w-0 flex-1">
          <Fretboard
            strings={projection.strings}
            fretCount={projection.fretCount}
            inlayFrets={projection.inlayFrets}
            notes={projection.notes}
            positions={projection.positions}
            viewMode={viewMode}
            labelMode={labelMode}
            activePosition={selectedPosition}
            viewportFocusRange={projection.viewportFocusRange}
            showPositionBoundaries={showPositionBoundaries}
            emphasizeRoots={emphasizeRoots}
            zoomLevel={zoomLevel}
            selectedLocations={selectedLocations}
            onNoteClick={toggleSelectedLocation}
            onClearSelection={clearSelectedLocation}
            onPositionSelect={(index) => void setSelectedPosition(index)}
          />
        </div>
      ) : status !== "error" ? (
        <div className="flex min-h-[16rem] items-center justify-center rounded-lg border border-border bg-surface text-sm text-text-secondary">
          Loading fretboard...
        </div>
      ) : null}

      {/* Fixed-height note readout bar */}
      <SelectedNoteBar note={selectedNote} onClear={clearSelectedLocation} />

      {/* Collapsible secondary theory panel */}
      {projection ? (
        <ScaleInfoPanel
          rootKey={projection.rootKey}
          scaleName={projection.scaleName}
          formula={projection.scaleFormula}
          stepPattern={projection.scaleStepPattern}
          description={projection.scaleDescription}
          scaleNotes={projection.scaleNotes}
        />
      ) : null}
    </div>
  );
}
