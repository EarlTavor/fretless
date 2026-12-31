import { fireEvent, render, screen, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { beforeEach, describe, expect, it, vi } from "vitest";
import { useScaleSelectionStore } from "@stores/useScaleSelectionStore";
import { useSettingsStore } from "@stores/useSettingsStore";
import { ScaleExplorerView } from "./index";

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
    description: "Five-note minor scale omitting the 2nd and 6th degrees.",
    noteCount: 5,
  },
  {
    id: "major_scale",
    name: "Major Scale",
    category: "major_minor",
    formula: "1 - 2 - 3 - 4 - 5 - 6 - 7",
    stepPattern: "W - W - H - W - W - W - H",
    description: "Seven-note diatonic major (Ionian) scale.",
    noteCount: 7,
  },
  {
    id: "minor_blues",
    name: "Minor Blues",
    category: "blues",
    formula: "1 - b3 - 4 - b5 - 5 - b7",
    stepPattern: "m3 - W - H - H - m3 - W",
    description: "Minor pentatonic with an added b5 blue note.",
    noteCount: 6,
  },
];

const sampleRoots = [
  { value: "C", label: "C", pitchClass: 0 },
  { value: "Db", label: "Db", pitchClass: 1 },
  { value: "D", label: "D", pitchClass: 2 },
  { value: "Eb", label: "Eb", pitchClass: 3 },
  { value: "E", label: "E", pitchClass: 4 },
  { value: "F", label: "F", pitchClass: 5 },
  { value: "F#", label: "F#", pitchClass: 6 },
  { value: "G", label: "G", pitchClass: 7 },
  { value: "Ab", label: "Ab", pitchClass: 8 },
  { value: "A", label: "A", pitchClass: 9 },
  { value: "Bb", label: "Bb", pitchClass: 10 },
  { value: "B", label: "B", pitchClass: 11 },
];

const pentPositions = Array.from({ length: 5 }, (_, i) => ({
  index: i + 1,
  label: `Position ${i + 1}`,
  fretRange: { min: 5 + i * 2, max: 8 + i * 2 },
  octaveVariants: [],
  locations: [],
}));

const tnpsPositions = Array.from({ length: 7 }, (_, i) => ({
  index: i + 1,
  label: `Pattern ${i + 1}`,
  fretRange: { min: 3 + i * 2, max: 8 + i * 2 },
  octaveVariants: [],
  locations: [],
}));

const baseNotes = [
  {
    stringNumber: 4,
    fret: 7,
    midi: 57,
    noteName: "A",
    octave: 3,
    frequencyHz: 220,
    degree: "1",
    isRoot: true,
    state: "root",
    positionId: 1,
  },
  {
    stringNumber: 3,
    fret: 5,
    midi: 60,
    noteName: "C",
    octave: 4,
    frequencyHz: 261.63,
    degree: "b3",
    isRoot: false,
    state: "scale",
    positionId: 1,
  },
];

function makeProjection(overrides: Record<string, unknown> = {}) {
  return {
    scaleId: "minor_pentatonic",
    scaleName: "Minor Pentatonic",
    scaleCategory: "pentatonic",
    scaleFormula: "1 - b3 - 4 - 5 - b7",
    scaleStepPattern: "m3 - W - W - m3 - W",
    scaleDescription: "Five-note minor scale omitting the 2nd and 6th degrees.",
    rootKey: "A",
    scaleNotes: [
      { name: "A", pitchClass: 9, degree: "1", intervalSymbol: "1", isRoot: true },
      { name: "C", pitchClass: 0, degree: "b3", intervalSymbol: "b3", isRoot: false },
    ],
    tuningId: "standard_6",
    tuningName: "Standard (E)",
    strings: [
      { number: 1, openPitchMidi: 64, label: "e" },
      { number: 2, openPitchMidi: 59, label: "B" },
      { number: 3, openPitchMidi: 55, label: "G" },
      { number: 4, openPitchMidi: 50, label: "D" },
      { number: 5, openPitchMidi: 45, label: "A" },
      { number: 6, openPitchMidi: 40, label: "E" },
    ],
    fretCount: 22,
    inlayFrets: [3, 5, 7, 9, 12, 15, 17, 19, 21],
    preferredAccidental: "auto",
    referenceA4Hz: 440,
    teachingSystemId: "pentatonic_5pos",
    viewMode: "full",
    labelMode: "note",
    activePosition: 1,
    positionsAvailable: true,
    positionsUnavailableReason: "",
    viewportFocusRange: { min: 0, max: 22 },
    positions: pentPositions,
    notes: baseNotes,
    ...overrides,
  };
}

describe("ScaleExplorerView", () => {
  beforeEach(() => {
    mockListScales.mockReset();
    mockListRootKeys.mockReset();
    mockListTeachingSystems.mockReset();
    mockGetFretboardProjection.mockReset();
    mockRecordScaleStudy.mockReset();

    mockListScales.mockResolvedValue(sampleScales);
    mockListRootKeys.mockResolvedValue(sampleRoots);
    mockListTeachingSystems.mockImplementation((scaleId: string) =>
      Promise.resolve(
        scaleId === "major_scale"
          ? [
              {
                id: "3nps",
                name: "Three-Notes-Per-String",
                description: "7 patterns",
                compatibleWithActiveTuning: true,
                incompatibilityReason: "",
              },
              {
                id: "caged",
                name: "CAGED System",
                description: "5 shapes",
                compatibleWithActiveTuning: false,
                incompatibilityReason: "Requires standard 6-string tuning intervals.",
              },
            ]
          : [
              {
                id: "pentatonic_5pos",
                name: "5-Position Pentatonic",
                description: "5 boxes",
                compatibleWithActiveTuning: true,
                incompatibilityReason: "",
              },
            ]
      )
    );
    mockGetFretboardProjection.mockImplementation((req: Record<string, unknown>) =>
      Promise.resolve(
        makeProjection({
          ...req,
          positions: req.scaleId === "major_scale" ? tnpsPositions : pentPositions,
          scaleName: req.scaleId === "major_scale" ? "Major Scale" : "Minor Pentatonic",
        })
      )
    );
    mockRecordScaleStudy.mockResolvedValue(undefined);

    Object.defineProperty(HTMLElement.prototype, "scrollTo", {
      configurable: true,
      writable: true,
      value: vi.fn(),
    });
    Object.defineProperty(window, "matchMedia", {
      configurable: true,
      writable: true,
      value: vi.fn().mockImplementation(() => ({
        matches: false,
        addEventListener: vi.fn(),
        removeEventListener: vi.fn(),
      })),
    });

    useSettingsStore.setState({
      settings: null,
      tunings: [],
      loadStatus: "idle",
      saveStatus: "idle",
      errorMessage: null,
    });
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

  it("renders grouped scales, 12 keys, dynamic 5 vs 7 positions, and Focus Position", async () => {
    const user = userEvent.setup();
    render(<ScaleExplorerView />);

    expect(await screen.findByLabelText("Scale")).toBeInTheDocument();
    expect(screen.getByRole("group", { name: "Pentatonic" })).toBeInTheDocument();
    expect(screen.getByRole("group", { name: "Major & Minor" })).toBeInTheDocument();
    expect(screen.getByRole("group", { name: "Blues" })).toBeInTheDocument();

    const keySelect = screen.getByLabelText("Root Key");
    expect(keySelect.querySelectorAll("option")).toHaveLength(12);

    // 5 positions initially for minor pentatonic inside PositionSelector.
    const posNav = screen.getByRole("navigation", { name: "Scale positions" });
    expect(within(posNav).getByRole("button", { name: /Position 5/i })).toBeInTheDocument();
    expect(within(posNav).queryByRole("button", { name: /Pattern 7/i })).not.toBeInTheDocument();

    // Focus Position switches to Position View while preserving scale and key.
    await user.click(screen.getByRole("button", { name: /Focus Position 1/i }));
    expect(useScaleSelectionStore.getState().viewMode).toBe("position");
    expect(useScaleSelectionStore.getState().scaleId).toBe("minor_pentatonic");
    expect(useScaleSelectionStore.getState().rootKey).toBe("A");

    // Switching to Major Scale dynamically renders 7 positions and disables incompatible CAGED option.
    await user.selectOptions(screen.getByLabelText("Scale"), "major_scale");
    expect(await within(posNav).findByRole("button", { name: /Pattern 7/i })).toBeInTheDocument();
    const cagedOption = screen.getByRole("option", { name: /CAGED System/i });
    expect(cagedOption).toBeDisabled();
  });

  it("shows SelectedNoteBar readout with Hz, clears on Escape, and toggles collapsible ScaleInfoPanel", async () => {
    const user = userEvent.setup();
    render(<ScaleExplorerView />);

    const a3Note = await screen.findByRole("button", {
      name: /A3, root, scale degree 1, String 4, Fret 7/i,
    });
    await user.click(a3Note);

    const readout = screen.getByTestId("selected-note-bar");
    expect(readout).toHaveTextContent("A3");
    expect(readout).toHaveTextContent("Root");
    expect(readout).toHaveTextContent("String 4 · Fret 7");
    expect(readout).toHaveTextContent("220.00 Hz");
    expect(readout.querySelector(".font-mono")).toHaveTextContent("220.00 Hz");

    fireEvent.keyDown(a3Note, { key: "Escape" });
    expect(readout).toHaveTextContent(/Click a note/i);

    const infoToggle = screen.getByRole("button", { name: /Scale Information/i });
    expect(infoToggle).toHaveAttribute("aria-expanded", "false");
    await user.click(infoToggle);
    expect(infoToggle).toHaveAttribute("aria-expanded", "true");
    expect(screen.getByText("1 - b3 - 4 - 5 - b7")).toBeInTheDocument();
    expect(screen.getByText("m3 - W - W - m3 - W")).toBeInTheDocument();
  });

  it("disables Position View and displays explanatory notice on incompatible tuning fallback", async () => {
    mockListTeachingSystems.mockResolvedValueOnce([
      {
        id: "pentatonic_5pos",
        name: "5-Position Pentatonic",
        description: "5 boxes",
        compatibleWithActiveTuning: false,
        incompatibilityReason: "Requires standard 6-string tuning intervals.",
      },
    ]);
    mockGetFretboardProjection.mockResolvedValueOnce(
      makeProjection({
        tuningId: "drop_d",
        tuningName: "Drop D",
        teachingSystemId: "",
        viewMode: "full",
        positionsAvailable: false,
        positionsUnavailableReason:
          "No position system supports Minor Pentatonic in Drop D tuning. Showing full fretboard.",
        positions: [],
      })
    );

    render(<ScaleExplorerView />);

    expect(
      await screen.findByText(/No position system supports Minor Pentatonic in Drop D tuning/i)
    ).toBeInTheDocument();
    expect(screen.getByRole("radio", { name: "Position View" })).toBeDisabled();
    expect(
      screen.getByRole("button", { name: /A3, root, scale degree 1, String 4, Fret 7/i })
    ).toBeInTheDocument();
  });

  it("renders error banner with Retry button and recovers", async () => {
    const user = userEvent.setup();
    mockGetFretboardProjection.mockRejectedValueOnce(new Error("Projection failed"));

    render(<ScaleExplorerView />);

    expect(await screen.findByText("Projection failed")).toBeInTheDocument();
    await user.click(screen.getByRole("button", { name: /Retry/i }));
    expect(
      await screen.findByRole("button", { name: /A3, root, scale degree 1, String 4, Fret 7/i })
    ).toBeInTheDocument();
  });

  it("displays system-consistent Focus button label for CAGED A Shape", async () => {
    const user = userEvent.setup();
    const cagedPositions = [
      { index: 1, label: "C Shape", fretRange: { min: 0, max: 3 }, octaveVariants: [], locations: [] },
      { index: 2, label: "A Shape", fretRange: { min: 2, max: 6 }, octaveVariants: [], locations: [] },
    ];
    mockListTeachingSystems.mockResolvedValue([
      {
        id: "caged",
        name: "CAGED System",
        description: "5 shapes",
        compatibleWithActiveTuning: true,
        incompatibilityReason: "",
      },
    ]);
    mockGetFretboardProjection.mockImplementation((req: Record<string, unknown>) =>
      Promise.resolve(
        makeProjection({
          ...req,
          teachingSystemId: "caged",
          positions: cagedPositions,
        })
      )
    );

    render(<ScaleExplorerView />);
    const posNav = await screen.findByRole("navigation", { name: "Scale positions" });
    await user.click(within(posNav).getByRole("button", { name: /A Shape/i }));

    expect(await screen.findByRole("button", { name: "Focus A Shape" })).toBeInTheDocument();
  });
});
