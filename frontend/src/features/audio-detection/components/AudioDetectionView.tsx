import { useMemo } from "react";
import { Fretboard } from "@shared/fretboard";
import { useAudioDetection } from "../hooks/useAudioDetection";
import { AudioStatusBanner } from "./AudioStatusBanner";
import { DetectedPitchCard } from "./DetectedPitchCard";
import { DeviceControlBar } from "./DeviceControlBar";
import { InputLevelMeter } from "./InputLevelMeter";
import { ScaleContextBar } from "./ScaleContextBar";
import { StringRangeFilter } from "./StringRangeFilter";

export function AudioDetectionView() {
  const ad = useAudioDetection();

  const fullFretRange = useMemo(
    () => ({ min: 0, max: ad.fretCount }),
    [ad.fretCount]
  );

  const selectedLocations = useMemo(() => [], []);
  const emptyPositions = useMemo(() => [], []);

  return (
    <div className="flex h-full min-h-0 w-full flex-col gap-3 p-5">
      <DeviceControlBar
        devices={ad.devices}
        selectedDeviceId={ad.selectedDeviceId}
        status={ad.status}
        busy={ad.busy}
        onDeviceChange={(id) => void ad.handleDeviceChange(id)}
        onRefresh={() => void ad.refreshDevices()}
        onStart={() => void ad.handleStart()}
        onStop={() => void ad.handleStop()}
      />

      <AudioStatusBanner
        status={ad.status}
        localError={ad.localError}
        noDevices={ad.devicesLoaded && ad.devices.length === 0}
        onRefresh={() => void ad.refreshDevices()}
        onRetry={() => void ad.handleStart()}
      />

      <div className="grid grid-cols-1 gap-3 lg:grid-cols-[1fr_auto_auto]">
        <InputLevelMeter
          level={ad.level}
          thresholdDB={ad.thresholdDB}
          active={ad.status.status === "listening"}
        />
        <ScaleContextBar
          scaleActive={ad.scaleActive}
          scales={ad.scales}
          rootKeys={ad.rootKeys}
          scaleId={ad.scaleId}
          rootKey={ad.rootKey}
          onToggleScale={ad.handleToggleScale}
          onScaleChange={ad.handleScaleChange}
          onRootKeyChange={ad.handleRootKeyChange}
        />
        <StringRangeFilter
          strings={ad.boardStrings}
          value={ad.stringRange}
          onChange={ad.handleStringRangeChange}
        />
      </div>

      <DetectedPitchCard
        pitch={ad.pitch}
        listening={ad.status.status === "listening"}
      />

      <div className="min-w-0 flex-1">
        <Fretboard
          strings={ad.boardStrings}
          fretCount={ad.fretCount}
          inlayFrets={ad.boardInlays}
          notes={ad.boardNotes}
          positions={emptyPositions}
          viewMode="full"
          labelMode="note"
          activePosition={0}
          viewportFocusRange={fullFretRange}
          showPositionBoundaries={false}
          emphasizeRoots={true}
          zoomLevel={1}
          selectedLocations={selectedLocations}
          detectedLocations={ad.detectedLocations}
          activeFretRange={ad.stringRange ? fullFretRange : undefined}
          activeStringRange={ad.stringRange ?? undefined}
        />
      </div>
    </div>
  );
}
