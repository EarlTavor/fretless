import { useCallback, useEffect, useRef, useState } from "react";
import { useWailsEvent } from "@shared/wails/useWailsEvent";
import {
  type AudioInputDeviceDTO,
  type AudioLevelEventDTO,
  type DetectionStatusDTO,
  getSettingsAudioStatus,
  listSettingsAudioDevices,
  startAudioInputTest,
  stopAudioInputTest,
} from "../api/settingsAudioApi";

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

export function useSettingsAudio() {
  const [devices, setDevices] = useState<AudioInputDeviceDTO[]>([]);
  const [isTesting, setIsTesting] = useState(false);
  const [testingDeviceId, setTestingDeviceId] = useState("");
  const [level, setLevel] = useState<AudioLevelEventDTO>(SILENT_LEVEL);
  const [audioError, setAudioError] = useState<string | null>(null);
  const [busy, setBusy] = useState(false);

  const isTestingRef = useRef(false);
  useEffect(() => {
    isTestingRef.current = isTesting;
  }, [isTesting]);

  const refreshDevices = useCallback(async () => {
    try {
      const list = await listSettingsAudioDevices();
      setDevices(list);
      setAudioError(null);
    } catch (error) {
      setAudioError(extractError(error, "Unable to list audio input devices."));
    }
  }, []);

  useEffect(() => {
    let cancelled = false;
    void Promise.all([
      listSettingsAudioDevices().catch(() => [] as AudioInputDeviceDTO[]),
      getSettingsAudioStatus().catch(() => null),
    ]).then(([list, st]) => {
      if (cancelled) return;
      setDevices(list);
      if (st && st.status === "listening") {
        setIsTesting(true);
        setTestingDeviceId(st.deviceId);
      }
    });

    return () => {
      cancelled = true;
      if (isTestingRef.current) {
        void stopAudioInputTest().catch(() => undefined);
      }
    };
  }, []);

  useWailsEvent<AudioLevelEventDTO>("audio:level", (data) => {
    if (isTestingRef.current) {
      setLevel(data);
    }
  });

  useWailsEvent<DetectionStatusDTO>("audio:status", (data) => {
    if (data.status === "error") {
      setIsTesting(false);
      setAudioError(data.errorMessage || "Audio input test failed.");
    } else if (data.status === "idle") {
      setIsTesting(false);
      setLevel(SILENT_LEVEL);
    }
  });

  const startTest = useCallback(
    async (deviceId: string, deviceName: string) => {
      setBusy(true);
      setAudioError(null);
      try {
        await startAudioInputTest(deviceId, deviceName);
        setIsTesting(true);
        setTestingDeviceId(deviceId);
      } catch (error) {
        setIsTesting(false);
        setAudioError(extractError(error, "Unable to start input test."));
      } finally {
        setBusy(false);
      }
    },
    []
  );

  const stopTest = useCallback(async () => {
    setBusy(true);
    try {
      await stopAudioInputTest();
      setIsTesting(false);
      setLevel(SILENT_LEVEL);
    } catch (error) {
      setAudioError(extractError(error, "Unable to stop input test."));
    } finally {
      setBusy(false);
    }
  }, []);

  return {
    devices,
    isTesting,
    testingDeviceId,
    level,
    audioError,
    busy,
    refreshDevices,
    startTest,
    stopTest,
  };
}
