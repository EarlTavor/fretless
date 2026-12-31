import { create } from "zustand";
import {
  type FretboardProjectionDTO,
  type RootKeyDTO,
  ScaleService,
  type ScaleSummaryDTO,
  type TeachingSystemDTO,
} from "@bindings/fretless/internal/delivery/wails";
import {
  DEFAULT_ZOOM,
  type FretLocationView,
  type FretRangeView,
  type FretboardLabelMode,
  type FretboardNoteState,
  type FretboardNoteView,
  type FretboardPositionView,
  type FretboardStringView,
  type FretboardViewMode,
  ZOOM_STEP,
  clampZoom,
} from "@shared/fretboard";
import type { AppSettingsDTO } from "@stores/useSettingsStore";

export type ScaleLoadStatus = "idle" | "loading" | "ready" | "error";

export interface ScaleNoteView {
  name: string;
  pitchClass: number;
  degree: string;
  intervalSymbol: string;
  isRoot: boolean;
}

export interface MappedProjectionView {
  scaleId: string;
  scaleName: string;
  scaleCategory: string;
  scaleFormula: string;
  scaleStepPattern: string;
  scaleDescription: string;
  rootKey: string;
  scaleNotes: ScaleNoteView[];
  tuningId: string;
  tuningName: string;
  strings: FretboardStringView[];
  fretCount: number;
  inlayFrets: number[];
  preferredAccidental: string;
  referenceA4Hz: number;
  teachingSystemId: string;
  viewMode: FretboardViewMode;
  labelMode: FretboardLabelMode;
  activePosition: number;
  positionsAvailable: boolean;
  positionsUnavailableReason: string;
  viewportFocusRange: FretRangeView;
  positions: FretboardPositionView[];
  notes: FretboardNoteView[];
}

interface ScaleSelectionState {
  scaleId: string;
  rootKey: string;
  teachingSystemId: string;
  viewMode: FretboardViewMode;
  selectedPosition: number;
  labelMode: FretboardLabelMode;
  showPositionBoundaries: boolean;
  emphasizeRoots: boolean;
  zoomLevel: number;
  selectedLocation: FretLocationView | null;
  scales: ScaleSummaryDTO[];
  rootKeys: RootKeyDTO[];
  teachingSystems: TeachingSystemDTO[];
  projection: MappedProjectionView | null;
  status: ScaleLoadStatus;
  errorMessage: string | null;
  hydratedDefaults: boolean;
  lastRecordedStudyKey: string | null;
  lastSyncedSettingsSignature: string | null;
  latestRequestId: number;
  initialize: (settings?: AppSettingsDTO | null) => Promise<void>;
  setScale: (scaleId: string) => Promise<void>;
  setRootKey: (rootKey: string) => Promise<void>;
  setTeachingSystem: (teachingSystemId: string) => Promise<void>;
  setViewMode: (viewMode: FretboardViewMode) => Promise<void>;
  setSelectedPosition: (positionIndex: number) => Promise<void>;
  focusPosition: (positionIndex: number) => Promise<void>;
  setLabelMode: (labelMode: FretboardLabelMode) => Promise<void>;
  togglePositionBoundaries: () => void;
  toggleEmphasizeRoots: () => void;
  zoomIn: () => void;
  zoomOut: () => void;
  resetZoom: () => void;
  toggleSelectedLocation: (loc: FretLocationView) => void;
  clearSelectedLocation: () => void;
  syncWithSettings: (settings: AppSettingsDTO) => Promise<void>;
  applySelection: (
    target: {
      scaleId: string;
      rootKey: string;
      teachingSystemId?: string;
      viewMode?: FretboardViewMode;
      positionIndex?: number;
    },
    settings?: AppSettingsDTO | null
  ) => Promise<void>;
  retry: () => Promise<void>;
}

const DEFAULT_SCALE_ID = "minor_pentatonic";
const DEFAULT_ROOT_KEY = "A";

function normalizeViewMode(raw: string | undefined): FretboardViewMode {
  return raw === "position" ? "position" : "full";
}

function normalizeLabelMode(raw: string | undefined): FretboardLabelMode {
  if (raw === "degree" || raw === "hidden") {
    return raw;
  }
  return "note";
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

function mapProjectionDTO(dto: FretboardProjectionDTO): MappedProjectionView {
  return {
    scaleId: dto.scaleId,
    scaleName: dto.scaleName,
    scaleCategory: dto.scaleCategory,
    scaleFormula: dto.scaleFormula,
    scaleStepPattern: dto.scaleStepPattern,
    scaleDescription: dto.scaleDescription,
    rootKey: dto.rootKey,
    scaleNotes: (dto.scaleNotes ?? []).map((n) => ({
      name: n.name,
      pitchClass: n.pitchClass,
      degree: n.degree,
      intervalSymbol: n.intervalSymbol,
      isRoot: n.isRoot,
    })),
    tuningId: dto.tuningId,
    tuningName: dto.tuningName,
    strings: (dto.strings ?? []).map((s) => ({
      number: s.number,
      label: s.label,
    })),
    fretCount: dto.fretCount,
    inlayFrets: dto.inlayFrets ?? [],
    preferredAccidental: dto.preferredAccidental,
    referenceA4Hz: dto.referenceA4Hz,
    teachingSystemId: dto.teachingSystemId,
    viewMode: normalizeViewMode(dto.viewMode),
    labelMode: normalizeLabelMode(dto.labelMode),
    activePosition: dto.activePosition,
    positionsAvailable: dto.positionsAvailable,
    positionsUnavailableReason: dto.positionsUnavailableReason,
    viewportFocusRange: {
      min: dto.viewportFocusRange.min,
      max: dto.viewportFocusRange.max,
    },
    positions: (dto.positions ?? []).map((p) => ({
      index: p.index,
      label: p.label,
      fretRange: { min: p.fretRange.min, max: p.fretRange.max },
      octaveVariants: (p.octaveVariants ?? []).map((v) => ({
        min: v.min,
        max: v.max,
      })),
      locations: (p.locations ?? []).map((loc) => ({
        stringNumber: loc.stringNumber,
        fret: loc.fret,
      })),
    })),
    notes: (dto.notes ?? []).map((n) => ({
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
    })),
  };
}

function resolveCompatibleSystemId(
  systems: readonly TeachingSystemDTO[],
  preferredId: string
): string {
  if (
    preferredId !== "" &&
    systems.some((s) => s.id === preferredId && s.compatibleWithActiveTuning)
  ) {
    return preferredId;
  }
  const firstCompatible = systems.find((s) => s.compatibleWithActiveTuning);
  return firstCompatible ? firstCompatible.id : "";
}

function studyKey(scaleId: string, rootKey: string, systemId: string): string {
  return `${scaleId}|${rootKey}|${systemId}`;
}

function settingsSignature(settings: AppSettingsDTO): string {
  return [
    settings.fretboard.tuningId,
    settings.fretboard.fretCount,
    settings.fretboard.preferredAccidental,
    settings.audio.referenceA4Hz,
  ].join("|");
}

function extractErrorMessage(error: unknown, fallback: string): string {
  if (error instanceof Error && error.message.trim().length > 0) {
    return error.message;
  }
  if (typeof error === "string" && error.trim().length > 0) {
    return error;
  }
  return fallback;
}

function clampPosition(index: number, count: number): number {
  if (count <= 0) {
    return 1;
  }
  return Math.min(count, Math.max(1, index));
}

export const useScaleSelectionStore = create<ScaleSelectionState>(
  (set, get) => {
    const loadProjection = async (options: {
      refreshSystems: boolean;
      recordStudy: boolean;
      seedStudyKey?: boolean;
    }): Promise<void> => {
      const requestId = get().latestRequestId + 1;
      set({ latestRequestId: requestId, status: "loading", errorMessage: null });

      try {
        const snapshot = get();
        let systems = snapshot.teachingSystems;
        let systemId = snapshot.teachingSystemId;

        if (options.refreshSystems || systems.length === 0) {
          const fetchedSystems = (await ScaleService.ListTeachingSystems(
            snapshot.scaleId
          )) ?? [];
          if (get().latestRequestId !== requestId) {
            return;
          }
          systems = fetchedSystems;
          systemId = resolveCompatibleSystemId(fetchedSystems, systemId);
        }

        const current = get();
        const dto = await ScaleService.GetFretboardProjection({
          scaleId: current.scaleId,
          rootKey: current.rootKey,
          teachingSystemId: systemId,
          viewMode: current.viewMode,
          labelMode: current.labelMode,
          activePosition: current.selectedPosition,
        });

        if (get().latestRequestId !== requestId) {
          return;
        }

        const mapped = mapProjectionDTO(dto);
        const nextStudyKey = studyKey(
          mapped.scaleId,
          mapped.rootKey,
          mapped.teachingSystemId
        );
        const prevStudyKey = get().lastRecordedStudyKey;
        const nextPosition = mapped.positionsAvailable
          ? clampPosition(
              mapped.activePosition || get().selectedPosition,
              mapped.positions.length
            )
          : 1;

        set({
          teachingSystems: systems,
          teachingSystemId: mapped.teachingSystemId,
          viewMode: mapped.viewMode,
          labelMode: mapped.labelMode,
          selectedPosition: nextPosition,
          projection: mapped,
          status: "ready",
          errorMessage: null,
          lastRecordedStudyKey: options.seedStudyKey
            ? nextStudyKey
            : options.recordStudy
              ? nextStudyKey
              : prevStudyKey,
        });

        if (options.recordStudy && nextStudyKey !== prevStudyKey) {
          void ScaleService.RecordScaleStudy({
            scaleId: mapped.scaleId,
            rootKey: mapped.rootKey,
            teachingSystemId: mapped.teachingSystemId,
          }).catch(() => undefined);
        }
      } catch (error) {
        if (get().latestRequestId !== requestId) {
          return;
        }
        set({
          status: "error",
          errorMessage: extractErrorMessage(
            error,
            "Unable to compute fretboard projection."
          ),
        });
      }
    };

    return {
      scaleId: DEFAULT_SCALE_ID,
      rootKey: DEFAULT_ROOT_KEY,
      teachingSystemId: "",
      viewMode: "full",
      selectedPosition: 1,
      labelMode: "note",
      showPositionBoundaries: true,
      emphasizeRoots: true,
      zoomLevel: DEFAULT_ZOOM,
      selectedLocation: null,
      scales: [],
      rootKeys: [],
      teachingSystems: [],
      projection: null,
      status: "idle",
      errorMessage: null,
      hydratedDefaults: false,
      lastRecordedStudyKey: null,
      lastSyncedSettingsSignature: null,
      latestRequestId: 0,

      initialize: async (settings) => {
        const state = get();
        const updates: Partial<ScaleSelectionState> = {};

        if (settings && !state.hydratedDefaults) {
          updates.viewMode = normalizeViewMode(
            settings.fretboard.defaultViewMode
          );
          updates.labelMode = normalizeLabelMode(
            settings.fretboard.defaultLabelMode
          );
          updates.hydratedDefaults = true;
          updates.lastSyncedSettingsSignature = settingsSignature(settings);
        }

        if (Object.keys(updates).length > 0) {
          set(updates);
        }

        if (state.scales.length === 0 || state.rootKeys.length === 0) {
          try {
            const [scales, rootKeys] = await Promise.all([
              ScaleService.ListScales(),
              ScaleService.ListRootKeys(),
            ]);
            set({
              scales: scales ?? [],
              rootKeys: rootKeys ?? [],
            });
          } catch (error) {
            set({
              status: "error",
              errorMessage: extractErrorMessage(
                error,
                "Unable to load scale catalog."
              ),
            });
            return;
          }
        }

        await loadProjection({
          refreshSystems: true,
          recordStudy: false,
          seedStudyKey: true,
        });
      },

      setScale: async (scaleId) => {
        set({
          scaleId,
          selectedPosition: 1,
          selectedLocation: null,
        });
        await loadProjection({ refreshSystems: true, recordStudy: true });
      },

      setRootKey: async (rootKey) => {
        set({
          rootKey,
          selectedLocation: null,
        });
        await loadProjection({ refreshSystems: false, recordStudy: true });
      },

      setTeachingSystem: async (teachingSystemId) => {
        set({
          teachingSystemId,
          selectedPosition: 1,
          selectedLocation: null,
        });
        await loadProjection({ refreshSystems: false, recordStudy: true });
      },

      setViewMode: async (viewMode) => {
        const proj = get().projection;
        if (viewMode === "position" && proj && !proj.positionsAvailable) {
          return;
        }
        if (get().viewMode === viewMode) {
          return;
        }
        set({ viewMode });
        await loadProjection({ refreshSystems: false, recordStudy: false });
      },

      setSelectedPosition: async (positionIndex) => {
        const count = get().projection?.positions.length ?? 0;
        const clamped = clampPosition(positionIndex, count);
        set({ selectedPosition: clamped });
        await loadProjection({ refreshSystems: false, recordStudy: false });
      },

      focusPosition: async (positionIndex) => {
        const proj = get().projection;
        if (proj && !proj.positionsAvailable) {
          return;
        }
        const count = proj?.positions.length ?? 0;
        const clamped = clampPosition(positionIndex, count);
        set({
          selectedPosition: clamped,
          viewMode: "position",
        });
        await loadProjection({ refreshSystems: false, recordStudy: false });
      },

      setLabelMode: async (labelMode) => {
        set({ labelMode });
        await loadProjection({ refreshSystems: false, recordStudy: false });
      },

      togglePositionBoundaries: () =>
        set((state) => ({
          showPositionBoundaries: !state.showPositionBoundaries,
        })),

      toggleEmphasizeRoots: () =>
        set((state) => ({ emphasizeRoots: !state.emphasizeRoots })),

      zoomIn: () =>
        set((state) => ({ zoomLevel: clampZoom(state.zoomLevel + ZOOM_STEP) })),

      zoomOut: () =>
        set((state) => ({ zoomLevel: clampZoom(state.zoomLevel - ZOOM_STEP) })),

      resetZoom: () => set({ zoomLevel: DEFAULT_ZOOM }),

      toggleSelectedLocation: (loc) =>
        set((state) => {
          const prev = state.selectedLocation;
          const isSame =
            prev !== null &&
            prev.stringNumber === loc.stringNumber &&
            prev.fret === loc.fret;
          return { selectedLocation: isSame ? null : loc };
        }),

      clearSelectedLocation: () => set({ selectedLocation: null }),

      syncWithSettings: async (settings) => {
        const sig = settingsSignature(settings);
        const state = get();
        const updates: Partial<ScaleSelectionState> = {};
        let shouldHydrate = false;

        if (!state.hydratedDefaults) {
          updates.viewMode = normalizeViewMode(
            settings.fretboard.defaultViewMode
          );
          updates.labelMode = normalizeLabelMode(
            settings.fretboard.defaultLabelMode
          );
          updates.hydratedDefaults = true;
          shouldHydrate = true;
        }

        const sigChanged =
          state.lastSyncedSettingsSignature !== null &&
          state.lastSyncedSettingsSignature !== sig;
        updates.lastSyncedSettingsSignature = sig;
        set(updates);

        if (state.status === "idle") {
          return;
        }

        if (sigChanged || shouldHydrate) {
          await loadProjection({
            refreshSystems: sigChanged,
            recordStudy: false,
            seedStudyKey: state.lastRecordedStudyKey === null,
          });
        }
      },

      applySelection: async (target, settings) => {
        const state = get();
        const updates: Partial<ScaleSelectionState> = {
          scaleId: target.scaleId,
          rootKey: target.rootKey,
          teachingSystemId: target.teachingSystemId ?? "",
          selectedPosition: target.positionIndex ?? 1,
          selectedLocation: null,
        };
        if (target.viewMode) {
          updates.viewMode = target.viewMode;
        }
        if (settings && !state.hydratedDefaults) {
          updates.labelMode = normalizeLabelMode(
            settings.fretboard.defaultLabelMode
          );
          if (!target.viewMode) {
            updates.viewMode = normalizeViewMode(
              settings.fretboard.defaultViewMode
            );
          }
          updates.hydratedDefaults = true;
          updates.lastSyncedSettingsSignature = settingsSignature(settings);
        }
        set(updates);

        if (get().scales.length === 0 || get().rootKeys.length === 0) {
          try {
            const [scales, rootKeys] = await Promise.all([
              ScaleService.ListScales(),
              ScaleService.ListRootKeys(),
            ]);
            set({
              scales: scales ?? [],
              rootKeys: rootKeys ?? [],
            });
          } catch (error) {
            set({
              status: "error",
              errorMessage: extractErrorMessage(
                error,
                "Unable to load scale catalog."
              ),
            });
            return;
          }
        }

        await loadProjection({
          refreshSystems: true,
          recordStudy: false,
          seedStudyKey: true,
        });
      },

      retry: async () => {
        await loadProjection({ refreshSystems: true, recordStudy: false });
      },
    };
  }
);
