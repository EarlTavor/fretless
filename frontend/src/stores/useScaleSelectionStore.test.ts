import { beforeEach, describe, expect, it, vi } from "vitest";
import { useScaleSelectionStore } from "@stores/useScaleSelectionStore";
import type { AppSettingsDTO } from "@stores/useSettingsStore";

const mockListScales = vi.fn();
const mockListRootKeys = vi.fn();
const mockListTeachingSystems = vi.fn();
const mockGetFretboardProjection = vi.fn();
const mockRecordScaleStudy = vi.fn();

vi.mock("@bindings/fretless/internal/delivery/wails", () => ({
  ScaleService: {
    ListScales: () => mockListScales(),
    ListRootKeys: () => mockListRootKeys(),
    ListTeachingSystems: (scaleId: string) => mockListTeachingSystems(scaleId),
    GetFretboardProjection: (req: unknown) => mockGetFretboardProjection(req),
    RecordScaleStudy: (req: unknown) => mockRecordScaleStudy(req),
  },
}));

const sampleScales = [
  {
    id: "minor_pentatonic",
    name: "Minor Pentatonic",
    category: "pentatonic",
    formula: "1 - b3 - 4 - 5 - b7",
    stepPattern: "m3 - W - W - m3 - W",
    description: "Five-note minor scale.",
    noteCount: 5,
  },
  {
    id: "major_scale",
    name: "Major Scale",
    category: "major_minor",
    formula: "1 - 2 - 3 - 4 - 5 - 6 - 7",
    stepPattern: "W - W - H - W - W - W - H",
    description: "Seven-note major scale.",
    noteCount: 7,
  },
];

const sampleRoots = [
  { value: "C", label: "C", pitchClass: 0 },
  { value: "Eb", label: "Eb", pitchClass: 3 },
  { value: "A", label: "A", pitchClass: 9 },
];

const stdPentSystems = [
  {
    id: "pentatonic_5pos",
    name: "5-Position Pentatonic",
    description: "5 boxes",
    compatibleWithActiveTuning: true,
    incompatibilityReason: "",
  },
  {
    id: "caged",
    name: "CAGED System",
    description: "5 shapes",
    compatibleWithActiveTuning: true,
    incompatibilityReason: "",
  },
];

const dropDPentSystems = [
  {
    id: "pentatonic_5pos",
    name: "5-Position Pentatonic",
    description: "5 boxes",
    compatibleWithActiveTuning: false,
    incompatibilityReason: "Requires standard 6-string tuning intervals.",
  },
];

const stdMajorSystems = [
  {
    id: "caged",
    name: "CAGED System",
    description: "5 shapes",
    compatibleWithActiveTuning: true,
    incompatibilityReason: "",
  },
  {
    id: "3nps",
    name: "Three-Notes-Per-String",
    description: "7 patterns",
    compatibleWithActiveTuning: true,
    incompatibilityReason: "",
  },
];

function makeProjection(overrides: Record<string, unknown> = {}) {
  return {
    scaleId: "minor_pentatonic",
    scaleName: "Minor Pentatonic",
    scaleCategory: "pentatonic",
    scaleFormula: "1 - b3 - 4 - 5 - b7",
    scaleStepPattern: "m3 - W - W - m3 - W",
    scaleDescription: "Five-note minor scale.",
    rootKey: "A",
    scaleNotes: [],
    tuningId: "standard_6",
    tuningName: "Standard (E)",
    strings: [{ number: 1, openPitchMidi: 64, label: "e" }],
    fretCount: 22,
    inlayFrets: [3, 5, 7, 9, 12],
    preferredAccidental: "auto",
    referenceA4Hz: 440,
    teachingSystemId: "pentatonic_5pos",
    viewMode: "full",
    labelMode: "note",
    activePosition: 1,
    positionsAvailable: true,
    positionsUnavailableReason: "",
    viewportFocusRange: { min: 0, max: 22 },
    positions: [
      { index: 1, label: "Position 1", fretRange: { min: 5, max: 8 }, octaveVariants: [], locations: [] },
      { index: 2, label: "Position 2", fretRange: { min: 7, max: 10 }, octaveVariants: [], locations: [] },
    ],
    notes: [],
    ...overrides,
  };
}

function makeSettings(overrides: Partial<AppSettingsDTO["fretboard"]> = {}, refA4 = 440): AppSettingsDTO {
  return {
    fretboard: {
      fretCount: 22,
      tuningId: "standard_6",
      defaultLabelMode: "note",
      defaultViewMode: "full",
      preferredAccidental: "auto",
      ...overrides,
    },
    audio: {
      inputDeviceId: "",
      inputDeviceName: "",
      channelMode: "auto",
      detectionThreshold: -45,
      referenceA4Hz: refA4,
    },
    practice: {
      defaultDifficulty: "beginner",
      strictSpelling: false,
      defaultQuestionCount: 10,
    },
    appearance: {
      uiScale: 1,
    },
  };
}

describe("useScaleSelectionStore", () => {
  beforeEach(() => {
    mockListScales.mockReset();
    mockListRootKeys.mockReset();
    mockListTeachingSystems.mockReset();
    mockGetFretboardProjection.mockReset();
    mockRecordScaleStudy.mockReset();

    mockListScales.mockResolvedValue(sampleScales);
    mockListRootKeys.mockResolvedValue(sampleRoots);
    mockListTeachingSystems.mockImplementation((scaleId: string) =>
      Promise.resolve(scaleId === "major_scale" ? stdMajorSystems : stdPentSystems)
    );
    mockGetFretboardProjection.mockImplementation((req: Record<string, unknown>) =>
      Promise.resolve(makeProjection(req))
    );
    mockRecordScaleStudy.mockResolvedValue(undefined);

    useScaleSelectionStore.setState({
      scaleId: "minor_pentatonic",
      rootKey: "A",
      teachingSystemId: "",
      viewMode: "full",
      selectedPosition: 1,
      labelMode: "note",
      showPositionBoundaries: true,
      emphasizeRoots: true,
      zoomLevel: 1.0,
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
    });
  });

  it("initializes without calling RecordScaleStudy and seeds lastRecordedStudyKey", async () => {
    await useScaleSelectionStore.getState().initialize(makeSettings({
      defaultViewMode: "position",
      defaultLabelMode: "degree",
    }));

    const state = useScaleSelectionStore.getState();
    expect(state.status).toBe("ready");
    expect(state.viewMode).toBe("position");
    expect(state.labelMode).toBe("degree");
    expect(state.teachingSystemId).toBe("pentatonic_5pos");
    expect(state.lastRecordedStudyKey).toBe("minor_pentatonic|A|pentatonic_5pos");
    expect(mockRecordScaleStudy).not.toHaveBeenCalled();

    // Re-selecting the already seeded root key is a no-op for study history.
    await useScaleSelectionStore.getState().setRootKey("A");
    expect(mockRecordScaleStudy).not.toHaveBeenCalled();
  });

  it("preserves scale, root key, and teaching system across view toggles without recording study", async () => {
    await useScaleSelectionStore.getState().initialize(makeSettings());
    await useScaleSelectionStore.getState().setViewMode("position");
    await useScaleSelectionStore.getState().setViewMode("full");
    await useScaleSelectionStore.getState().focusPosition(2);

    const state = useScaleSelectionStore.getState();
    expect(state.scaleId).toBe("minor_pentatonic");
    expect(state.rootKey).toBe("A");
    expect(state.teachingSystemId).toBe("pentatonic_5pos");
    expect(state.viewMode).toBe("position");
    expect(state.selectedPosition).toBe(2);
    expect(mockRecordScaleStudy).not.toHaveBeenCalled();
  });

  it("records study once on explicit scale change, clears selection, and resets position", async () => {
    await useScaleSelectionStore.getState().initialize(makeSettings());
    useScaleSelectionStore.setState({
      selectedLocation: { stringNumber: 4, fret: 7 },
      selectedPosition: 2,
    });

    await useScaleSelectionStore.getState().setScale("major_scale");

    const state = useScaleSelectionStore.getState();
    expect(state.selectedLocation).toBeNull();
    expect(state.selectedPosition).toBe(1);
    expect(state.teachingSystemId).toBe("caged");
    expect(mockRecordScaleStudy).toHaveBeenCalledTimes(1);
    expect(mockRecordScaleStudy).toHaveBeenCalledWith({
      scaleId: "major_scale",
      rootKey: "A",
      teachingSystemId: "caged",
    });
  });

  it("discards stale out-of-order async projection responses", async () => {
    await useScaleSelectionStore.getState().initialize(makeSettings());

    let resolveFirst!: (val: unknown) => void;
    let resolveSecond!: (val: unknown) => void;
    mockGetFretboardProjection
      .mockReturnValueOnce(new Promise((r) => { resolveFirst = r; }))
      .mockReturnValueOnce(new Promise((r) => { resolveSecond = r; }));

    const p1 = useScaleSelectionStore.getState().setRootKey("C");
    const p2 = useScaleSelectionStore.getState().setRootKey("Eb");

    resolveSecond(makeProjection({ rootKey: "Eb" }));
    await p2;

    resolveFirst(makeProjection({ rootKey: "C" }));
    await p1;

    expect(useScaleSelectionStore.getState().projection?.rootKey).toBe("Eb");
    expect(mockRecordScaleStudy).toHaveBeenCalledTimes(1);
    expect(mockRecordScaleStudy).toHaveBeenCalledWith({
      scaleId: "minor_pentatonic",
      rootKey: "Eb",
      teachingSystemId: "pentatonic_5pos",
    });
  });

  it("re-syncs with settings changes and drops incompatible teachingSystemId on Drop D", async () => {
    await useScaleSelectionStore.getState().initialize(makeSettings());
    expect(useScaleSelectionStore.getState().teachingSystemId).toBe("pentatonic_5pos");

    mockListTeachingSystems.mockResolvedValueOnce(dropDPentSystems);
    mockGetFretboardProjection.mockResolvedValueOnce(
      makeProjection({
        tuningId: "drop_d",
        teachingSystemId: "",
        viewMode: "full",
        positionsAvailable: false,
        positionsUnavailableReason: "No position system supports Minor Pentatonic in Drop D tuning.",
        positions: [],
      })
    );

    await useScaleSelectionStore
      .getState()
      .syncWithSettings(makeSettings({ tuningId: "drop_d" }));

    const state = useScaleSelectionStore.getState();
    expect(state.scaleId).toBe("minor_pentatonic");
    expect(state.rootKey).toBe("A");
    expect(state.teachingSystemId).toBe("");
    expect(state.viewMode).toBe("full");
    expect(state.projection?.positionsAvailable).toBe(false);
    expect(mockRecordScaleStudy).not.toHaveBeenCalled();

    // Switching to position view is a no-op when positions are unavailable.
    await useScaleSelectionStore.getState().setViewMode("position");
    expect(useScaleSelectionStore.getState().viewMode).toBe("full");
  });

  it("applies external resume selection cleanly even from idle state", async () => {
    await useScaleSelectionStore.getState().applySelection(
      {
        scaleId: "major_scale",
        rootKey: "C",
        teachingSystemId: "3nps",
        viewMode: "full",
        positionIndex: 2,
      },
      makeSettings()
    );

    const state = useScaleSelectionStore.getState();
    expect(state.status).toBe("ready");
    expect(state.scaleId).toBe("major_scale");
    expect(state.rootKey).toBe("C");
    expect(state.teachingSystemId).toBe("3nps");
    expect(state.viewMode).toBe("full");
    expect(state.selectedPosition).toBe(2);
    expect(state.selectedLocation).toBeNull();
    expect(mockRecordScaleStudy).not.toHaveBeenCalled();
  });
});
