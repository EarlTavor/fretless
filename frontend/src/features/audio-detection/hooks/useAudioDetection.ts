import { useCallback, useEffect, useMemo, useRef, useState } from "react";
import type {
  DetectedFretMarker,
  FretboardNoteState,
  FretboardNoteView,
  FretboardStringView,
  StringRangeView,
} from "@shared/fretboard";
import { useWailsEvent } from "@shared/wails/useWailsEvent";
import { useScaleSelectionStore } from "@stores/useScaleSelectionStore";
import { useSettingsStore } from "@stores/useSettingsStore";
import {
  type AudioInputDeviceDTO,
  type AudioLevelEventDTO,
  type DetectionStatusDTO,
  type FretboardProjectionDTO,
  type PitchDetectedEventDTO,
  type RootKeyDTO,
  type ScaleSummaryDTO,
  fetchScaleCatalog,
  fetchScaleProjection,
  getDetectionStatus,
  listInputDevices,
  startDetection,
  stopDetection,
  updateDetectionContext,
} from "../api/audioApi";

const STANDARD_INLAYS = [3, 5, 7, 9, 12, 15, 17, 19, 21, 24] as const;

const IDLE_STATUS: DetectionStatusDTO = {
  status: "idle",
  deviceId: "",
  deviceName: "",
  sampleRate: 0,
  channels: 0,
  errorCode: "",
  errorMessage: "",
  warningMessage: "",
};

const SILENT_LEVEL: AudioLevelEventDTO = {
  rms: 0,
  db: -100,
  clipped: false,
};

function extractError(error: unknown, fallback: string): string {
  if (error instanceof Error && error.message.trim().length > 0) {
    return error.message;
  }
  if (typeof error === "string" && error.trim().length > 0) {
    return error;
  }
  return fallback;
}

function normalizeNoteState(raw: string): FretboardNoteState {
  switch (raw) {
    case "root":
    case "scale":
    case "selected":
    case "detected":
    case "muted":
      return raw;
    default:
      return "scale";
  }
}

export function useAudioDetection() {
  const settings = useSettingsStore((s) => s.settings);
  const tunings = useSettingsStore((s) => s.tunings);
  const saveSettings = useSettingsStore((s) => s.saveSettings);

  const [devices, setDevices] = useState<AudioInputDeviceDTO[]>([]);
  const [devicesLoaded, setDevicesLoaded] = useState(false);
  const [status, setStatus] = useState<DetectionStatusDTO>(IDLE_STATUS);
  const [level, setLevel] = useState<AudioLevelEventDTO>(SILENT_LEVEL);
  const [pitch, setPitch] = useState<PitchDetectedEventDTO | null>(null);
  const [localError, setLocalError] = useState<string | null>(null);
  const [busy, setBusy] = useState(false);

  const [scales, setScales] = useState<ScaleSummaryDTO[]>([]);
  const [rootKeys, setRootKeys] = useState<RootKeyDTO[]>([]);
  const [scaleActive, setScaleActive] = useState(false);
  const [scaleId, setScaleId] = useState("");
  const [rootKey, setRootKey] = useState("");
  const [scaleProjection, setScaleProjection] =
    useState<FretboardProjectionDTO | null>(null);
  const [stringRange, setStringRange] = useState<StringRangeView | null>(null);

  const isListeningRef = useRef(false);
  useEffect(() => {
    isListeningRef.current = status.status === "listening";
  }, [status.status]);

  const refreshDevices = useCallback(async () => {
    try {
      const list = await listInputDevices();
      setDevices(list);
      setDevicesLoaded(true);
    } catch (error) {
      setDevicesLoaded(true);
      setLocalError(extractError(error, "Unable to list audio input devices."));
    }
  }, []);

  useEffect(() => {
    let cancelled = false;

    void Promise.all([
      listInputDevices().catch(() => [] as AudioInputDeviceDTO[]),
      getDetectionStatus().catch(() => IDLE_STATUS),
      fetchScaleCatalog().catch(() => ({ scales: [], rootKeys: [] })),
    ]).then(([devs, st, catalog]) => {
      if (cancelled) return;
      setDevices(devs);
      setDevicesLoaded(true);
      setStatus(st);
      setScales(catalog.scales);
      setRootKeys(catalog.rootKeys);
    });

    return () => {
      cancelled = true;
      if (isListeningRef.current) {
        void stopDetection().catch(() => undefined);
      }
    };
  }, []);

  useWailsEvent<PitchDetectedEventDTO>("audio:pitch", (data) => {
    setPitch(data.active ? data : null);
  });

  useWailsEvent<AudioLevelEventDTO>("audio:level", (data) => {
    setLevel(data);
  });

  useWailsEvent<DetectionStatusDTO>("audio:status", (data) => {
    setStatus(data);
    if (data.status === "error" || data.status === "idle") {
      setPitch(null);
    }
    if (data.status !== "error") {
      setLocalError(null);
    }
  });

  const fretCount = settings?.fretboard.fretCount ?? 22;
  const tuningId = settings?.fretboard.tuningId;
  const preferredAccidental = settings?.fretboard.preferredAccidental;
  const referenceA4Hz = settings?.audio.referenceA4Hz;
  const thresholdDB = settings?.audio.detectionThreshold ?? -45;
  const selectedDeviceId = settings?.audio.inputDeviceId ?? "";
  const selectedDeviceName = settings?.audio.inputDeviceName ?? "";

  useEffect(() => {
    if (!scaleActive || !scaleId || !rootKey) {
      return;
    }
    let cancelled = false;
    void fetchScaleProjection(scaleId, rootKey)
      .then((proj) => {
        if (!cancelled) setScaleProjection(proj);
      })
      .catch(() => {
        if (!cancelled) setScaleProjection(null);
      });
    return () => {
      cancelled = true;
    };
  }, [
    scaleActive,
    scaleId,
    rootKey,
    tuningId,
    fretCount,
    preferredAccidental,
    referenceA4Hz,
  ]);

  const chromaticStrings = useMemo<FretboardStringView[]>(() => {
    const activeTuning =
      tunings.find((t) => t.id === tuningId) ?? tunings[0];
    const labels = activeTuning?.labels ?? ["E", "A", "D", "G", "B", "e"];
    const highToLow = [...labels].reverse();
    return highToLow.map((label, idx) => ({
      number: idx + 1,
      label,
    }));
  }, [tunings, tuningId]);

  const boardStrings = useMemo<FretboardStringView[]>(() => {
    const scaleStrings = scaleProjection?.strings ?? [];
    if (scaleActive && scaleStrings.length > 0) {
      return scaleStrings.map((s) => ({
        number: s.number,
        label: s.label,
      }));
    }
    return chromaticStrings;
  }, [scaleActive, scaleProjection, chromaticStrings]);

  const boardInlays = useMemo(
    () => STANDARD_INLAYS.filter((f) => f <= fretCount),
    [fretCount]
  );

  const boardNotes = useMemo<FretboardNoteView[]>(() => {
    if (!scaleActive || !scaleProjection) {
      return [];
    }
    return (scaleProjection.notes ?? []).map((n) => ({
      stringNumber: n.stringNumber,
      fret: n.fret,
      midi: n.midi,
      noteName: n.noteName,
      octave: n.octave,
      frequencyHz: n.frequencyHz,
      degree: n.degree,
      isRoot: n.isRoot,
      state: normalizeNoteState(n.state),
      positionId: n.positionId,
    }));
  }, [scaleActive, scaleProjection]);

  const boardNoteKeySet = useMemo(() => {
    const set = new Set<string>();
    for (const n of boardNotes) {
      set.add(`${n.stringNumber}:${n.fret}`);
    }
    return set;
  }, [boardNotes]);

  const detectedLocations = useMemo<DetectedFretMarker[]>(() => {
    if (!pitch || !pitch.active) {
      return [];
    }
    return (pitch.candidateLocations ?? []).map((loc) => ({
      stringNumber: loc.stringNumber,
      fret: loc.fret,
      inScale: pitch.scaleActive ? pitch.inSelectedScale : undefined,
      isRoot: pitch.scaleActive ? pitch.isRoot : false,
      noteName: pitch.noteName,
      degree: pitch.degree || undefined,
      hasUnderlyingNote: boardNoteKeySet.has(`${loc.stringNumber}:${loc.fret}`),
    }));
  }, [pitch, boardNoteKeySet]);

  const pushContext = useCallback(
    async (
      nextScaleActive: boolean,
      nextScaleId: string,
      nextRootKey: string,
      nextStringRange: StringRangeView | null
    ) => {
      try {
        await updateDetectionContext({
          scaleActive: nextScaleActive,
          scaleId: nextScaleActive ? nextScaleId : "",
          rootKey: nextScaleActive ? nextRootKey : "",
          stringRange: nextStringRange,
        });
      } catch (error) {
        setLocalError(
          extractError(error, "Unable to update detection context.")
        );
      }
    },
    []
  );

  const handleToggleScale = useCallback(
    (enabled: boolean) => {
      if (!enabled) {
        setScaleActive(false);
        setScaleProjection(null);
        void pushContext(false, "", "", stringRange);
        return;
      }
      const seeded = useScaleSelectionStore.getState();
      const nextScaleId = scaleId || seeded.scaleId || "minor_pentatonic";
      const nextRootKey = rootKey || seeded.rootKey || "A";
      setScaleActive(true);
      setScaleId(nextScaleId);
      setRootKey(nextRootKey);
      void pushContext(true, nextScaleId, nextRootKey, stringRange);
    },
    [scaleId, rootKey, stringRange, pushContext]
  );

  const handleScaleChange = useCallback(
    (nextScaleId: string) => {
      setScaleId(nextScaleId);
      if (scaleActive) {
        void pushContext(true, nextScaleId, rootKey, stringRange);
      }
    },
    [scaleActive, rootKey, stringRange, pushContext]
  );

  const handleRootKeyChange = useCallback(
    (nextRootKey: string) => {
      setRootKey(nextRootKey);
      if (scaleActive) {
        void pushContext(true, scaleId, nextRootKey, stringRange);
      }
    },
    [scaleActive, scaleId, stringRange, pushContext]
  );

  const handleStringRangeChange = useCallback(
    (next: StringRangeView | null) => {
      setStringRange(next);
      void pushContext(scaleActive, scaleId, rootKey, next);
    },
    [scaleActive, scaleId, rootKey, pushContext]
  );

  const handleDeviceChange = useCallback(
    async (deviceId: string) => {
      if (!settings) return;
      const match = devices.find((d) => d.id === deviceId);
      const nextName = match?.name ?? "";
      await saveSettings({
        ...settings,
        audio: {
          ...settings.audio,
          inputDeviceId: deviceId,
          inputDeviceName: nextName,
        },
      });
    },
    [settings, devices, saveSettings]
  );

  const handleStart = useCallback(async () => {
    setBusy(true);
    setLocalError(null);
    try {
      const st = await startDetection({
        deviceId: selectedDeviceId,
        fallbackDeviceName: selectedDeviceName,
        context: {
          scaleActive,
          scaleId: scaleActive ? scaleId : "",
          rootKey: scaleActive ? rootKey : "",
          stringRange,
        },
      });
      setStatus(st);
    } catch (error) {
      setLocalError(extractError(error, "Unable to start audio detection."));
    } finally {
      setBusy(false);
    }
  }, [
    selectedDeviceId,
    selectedDeviceName,
    scaleActive,
    scaleId,
    rootKey,
    stringRange,
  ]);

  const handleStop = useCallback(async () => {
    setBusy(true);
    try {
      await stopDetection();
      setStatus(IDLE_STATUS);
      setPitch(null);
      setLevel(SILENT_LEVEL);
    } catch (error) {
      setLocalError(extractError(error, "Unable to stop audio detection."));
    } finally {
      setBusy(false);
    }
  }, []);

  return {
    devices,
    devicesLoaded,
    selectedDeviceId,
    status,
    level,
    pitch,
    thresholdDB,
    localError,
    busy,
    scales,
    rootKeys,
    scaleActive,
    scaleId,
    rootKey,
    stringRange,
    fretCount,
    boardStrings,
    boardInlays,
    boardNotes,
    detectedLocations,
    refreshDevices,
    handleDeviceChange,
    handleStart,
    handleStop,
    handleToggleScale,
    handleScaleChange,
    handleRootKeyChange,
    handleStringRangeChange,
  };
}
