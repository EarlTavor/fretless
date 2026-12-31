import {
  AudioService,
  type AudioInputDeviceDTO,
  type AudioLevelEventDTO,
  type DetectionStatusDTO,
} from "@bindings/fretless/internal/delivery/wails";

export type { AudioInputDeviceDTO, AudioLevelEventDTO, DetectionStatusDTO };

export async function listSettingsAudioDevices(): Promise<
  AudioInputDeviceDTO[]
> {
  const list = await AudioService.ListInputDevices();
  return (list ?? []).map((dev) => ({
    ...dev,
    supportedRates: dev.supportedRates ?? [],
  }));
}

export async function getSettingsAudioStatus(): Promise<DetectionStatusDTO> {
  return AudioService.GetStatus();
}

export async function startAudioInputTest(
  deviceId: string,
  fallbackDeviceName: string
): Promise<DetectionStatusDTO> {
  return AudioService.StartDetection({
    deviceId,
    fallbackDeviceName,
    context: {
      scaleActive: false,
      scaleId: "",
      rootKey: "",
      stringRange: null,
    },
  });
}

export async function stopAudioInputTest(): Promise<void> {
  return AudioService.StopDetection();
}
