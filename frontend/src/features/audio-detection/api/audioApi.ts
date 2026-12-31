import {
  AudioService,
  type AudioInputDeviceDTO,
  type AudioLevelEventDTO,
  type DetectionContextDTO,
  type DetectionStatusDTO,
  type FretboardProjectionDTO,
  type PitchDetectedEventDTO,
  type RootKeyDTO,
  ScaleService,
  type ScaleSummaryDTO,
  type StartDetectionRequestDTO,
} from "@bindings/fretless/internal/delivery/wails";

export type {
  AudioInputDeviceDTO,
  AudioLevelEventDTO,
  DetectionContextDTO,
  DetectionStatusDTO,
  FretboardProjectionDTO,
  PitchDetectedEventDTO,
  RootKeyDTO,
  ScaleSummaryDTO,
  StartDetectionRequestDTO,
};

export async function listInputDevices(): Promise<AudioInputDeviceDTO[]> {
  const list = await AudioService.ListInputDevices();
  return (list ?? []).map((dev) => ({
    ...dev,
    supportedRates: dev.supportedRates ?? [],
  }));
}

export async function getDetectionStatus(): Promise<DetectionStatusDTO> {
  return AudioService.GetStatus();
}

export async function startDetection(
  req: StartDetectionRequestDTO
): Promise<DetectionStatusDTO> {
  return AudioService.StartDetection(req);
}

export async function stopDetection(): Promise<void> {
  return AudioService.StopDetection();
}

export async function updateDetectionContext(
  req: DetectionContextDTO
): Promise<void> {
  return AudioService.UpdateDetectionContext(req);
}

export async function fetchScaleCatalog(): Promise<{
  scales: ScaleSummaryDTO[];
  rootKeys: RootKeyDTO[];
}> {
  const [scales, rootKeys] = await Promise.all([
    ScaleService.ListScales(),
    ScaleService.ListRootKeys(),
  ]);
  return {
    scales: scales ?? [],
    rootKeys: rootKeys ?? [],
  };
}

export async function fetchScaleProjection(
  scaleId: string,
  rootKey: string
): Promise<FretboardProjectionDTO> {
  const dto = await ScaleService.GetFretboardProjection({
    scaleId,
    rootKey,
    teachingSystemId: "",
    viewMode: "full",
    labelMode: "note",
    activePosition: 1,
  });
  return {
    ...dto,
    strings: dto.strings ?? [],
    inlayFrets: dto.inlayFrets ?? [],
    positions: dto.positions ?? [],
    notes: dto.notes ?? [],
    scaleNotes: dto.scaleNotes ?? [],
  };
}
