import { act, render, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { beforeEach, describe, expect, it, vi } from "vitest";
import { AudioDetectionView } from "@features/audio-detection";
import { useScaleSelectionStore } from "@stores/useScaleSelectionStore";
import { useSettingsStore } from "@stores/useSettingsStore";

const mockListInputDevices = vi.fn();
const mockStartDetection = vi.fn();
const mockStopDetection = vi.fn();
const mockUpdateDetectionContext = vi.fn();
const mockGetStatus = vi.fn();
const mockListScales = vi.fn();
const mockListRootKeys = vi.fn();
const mockGetFretboardProjection = vi.fn();
const mockUpdateSettings = vi.fn();
const mockEventsOn = vi.fn();
const mockUnsubscribe = vi.fn();

const eventHandlers = new Map<string, (event: { data: unknown }) => void>();

vi.mock("@wailsio/runtime", () => ({
  Events: {
    On: (name: string, cb: (event: { data: unknown }) => void) => {
      eventHandlers.set(name, cb);
      mockEventsOn(name, cb);
      return mockUnsubscribe;
    },
  },
}));

vi.mock("@bindings/fretless/internal/delivery/wails", () => ({
  AudioService: {
    ListInputDevices: () => mockListInputDevices(),
    StartDetection: (req: unknown) => mockStartDetection(req),
    StopDetection: () => mockStopDetection(),
    UpdateDetectionContext: (req: unknown) => mockUpdateDetectionContext(req),
    GetStatus: () => mockGetStatus(),
  },
  ScaleService: {
    ListScales: () => mockListScales(),
    ListRootKeys: () => mockListRootKeys(),
    GetFretboardProjection: (req: unknown) => mockGetFretboardProjection(req),
  },
  SettingsService: {
    GetSettings: vi.fn(),
    UpdateSettings: (req: unknown) => mockUpdateSettings(req),
    ResetSettings: vi.fn(),
    ListTunings: vi.fn(),
  },
}));

const sampleSettings = {
  fretboard: {
    fretCount: 22,
    tuningId: "standard_6",
    defaultLabelMode: "note",
    defaultViewMode: "full",
    preferredAccidental: "auto",
  },
  audio: {
    inputDeviceId: "dev-1",
    inputDeviceName: "Tank-G",
    channelMode: "auto",
    detectionThreshold: -45,
    referenceA4Hz: 440,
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

const sampleDevices = [
  { id: "dev-1", name: "Tank-G", isDefault: true, maxChannels: 2, supportedRates: [44100] },
  { id: "dev-2", name: "Scarlett Solo", isDefault: false, maxChannels: 2, supportedRates: [48000] },
];

const sampleScales = [
  { id: "minor_pentatonic", name: "Minor Pentatonic", category: "pentatonic", formula: "1 - b3 - 4 - 5 - b7", stepPattern: "", description: "", noteCount: 5 },
  { id: "major_scale", name: "Major Scale", category: "major_minor", formula: "1 - 2 - 3 - 4 - 5 - 6 - 7", stepPattern: "", description: "", noteCount: 7 },
];

const sampleRootKeys = [
  { value: "A", label: "A", pitchClass: 9 },
  { value: "C", label: "C", pitchClass: 0 },
];

const sampleProjection = {
  scaleId: "minor_pentatonic",
  scaleName: "Minor Pentatonic",
  scaleCategory: "pentatonic",
  scaleFormula: "1 - b3 - 4 - 5 - b7",
  scaleStepPattern: "",
  scaleDescription: "",
  rootKey: "A",
  scaleNotes: [],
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
  positions: [],
  notes: [
    { stringNumber: 1, fret: 0, midi: 64, noteName: "E", octave: 4, frequencyHz: 329.63, degree: "5", isRoot: false, state: "scale", positionId: 0 },
  ],
};

describe("AudioDetectionView", () => {
  beforeEach(() => {
    eventHandlers.clear();
    mockListInputDevices.mockReset().mockResolvedValue(sampleDevices);
    mockStartDetection.mockReset().mockResolvedValue({
      status: "listening",
      deviceId: "dev-1",
      deviceName: "Tank-G",
      sampleRate: 44100,
      channels: 2,
      errorCode: "",
      errorMessage: "",
      warningMessage: "",
    });
    mockStopDetection.mockReset().mockResolvedValue(undefined);
    mockUpdateDetectionContext.mockReset().mockResolvedValue(undefined);
    mockGetStatus.mockReset().mockResolvedValue({
      status: "idle",
      deviceId: "",
      deviceName: "",
      sampleRate: 0,
      channels: 0,
      errorCode: "",
      errorMessage: "",
      warningMessage: "",
    });
    mockListScales.mockReset().mockResolvedValue(sampleScales);
    mockListRootKeys.mockReset().mockResolvedValue(sampleRootKeys);
    mockGetFretboardProjection.mockReset().mockResolvedValue(sampleProjection);
    mockUpdateSettings.mockReset().mockImplementation(async (next) => next);
    mockEventsOn.mockReset();
    mockUnsubscribe.mockReset();

    useSettingsStore.setState({
      settings: sampleSettings,
      tunings: [{ id: "standard_6", name: "Standard (E)", stringCount: 6, labels: ["E", "A", "D", "G", "B", "e"] }],
      loadStatus: "ready",
      saveStatus: "idle",
      errorMessage: null,
    });
    useScaleSelectionStore.setState({
      scaleId: "minor_pentatonic",
      rootKey: "A",
      selectedPosition: 3,
    });
  });

  it("defaults to Chromatic, syncs GetStatus, displays all 5 E4 locations, and auto-stops on unmount", async () => {
    const user = userEvent.setup();
    const { unmount } = render(<AudioDetectionView />);

    await waitFor(() => {
      expect(mockListInputDevices).toHaveBeenCalledTimes(1);
      expect(mockGetStatus).toHaveBeenCalledTimes(1);
    });

    const toggle = screen.getByRole("switch", { name: /Compare with Scale/i });
    expect(toggle).toHaveAttribute("aria-checked", "false");

    await user.click(screen.getByRole("button", { name: "Start Detection" }));
    expect(mockStartDetection).toHaveBeenCalledWith({
      deviceId: "dev-1",
      fallbackDeviceName: "Tank-G",
      context: {
        scaleActive: false,
        scaleId: "",
        rootKey: "",
        stringRange: null,
      },
    });

    act(() => {
      eventHandlers.get("audio:pitch")?.({
        data: {
          active: true,
          noteName: "E",
          octave: 4,
          pitchClass: 4,
          midi: 64,
          frequencyHz: 329.63,
          cents: 2.1,
          confidence: 0.94,
          stability: 0.91,
          timestamp: "2026-12-30T12:00:00.000Z",
          scaleActive: false,
          inSelectedScale: false,
          degree: "",
          isRoot: false,
          candidateLocations: [
            { stringNumber: 1, fret: 0 },
            { stringNumber: 2, fret: 5 },
            { stringNumber: 3, fret: 9 },
            { stringNumber: 4, fret: 14 },
            { stringNumber: 5, fret: 19 },
          ],
        },
      });
    });

    expect(await screen.findByTestId("detected-note-label")).toHaveTextContent("E4");
    expect(screen.getByText(/329\.6 Hz/)).toBeInTheDocument();
    expect(screen.getByText(/\+2\.1 ¢/)).toBeInTheDocument();
    expect(screen.getByText("Chromatic")).toBeInTheDocument();
    expect(screen.getByText("S1 F0")).toBeInTheDocument();
    expect(screen.getByText("S2 F5")).toBeInTheDocument();
    expect(screen.getByText("S3 F9")).toBeInTheDocument();
    expect(screen.getByText("S4 F14")).toBeInTheDocument();
    expect(screen.getByText("S5 F19")).toBeInTheDocument();
    expect(screen.getByTestId("detected-marker-1-0")).toBeInTheDocument();
    expect(screen.getByTestId("detected-marker-5-19")).toBeInTheDocument();

    unmount();
    expect(mockStopDetection).toHaveBeenCalledTimes(1);
  });

  it("toggles scale comparison seeded from Scale Explorer without mutating Scale Explorer store", async () => {
    const user = userEvent.setup();
    render(<AudioDetectionView />);

    await waitFor(() => expect(mockListScales).toHaveBeenCalled());
    await user.click(screen.getByRole("switch", { name: /Compare with Scale/i }));

    expect(mockUpdateDetectionContext).toHaveBeenCalledWith({
      scaleActive: true,
      scaleId: "minor_pentatonic",
      rootKey: "A",
      stringRange: null,
    });

    const scaleSelect = await screen.findByLabelText("Scale");
    await user.selectOptions(scaleSelect, "major_scale");

    expect(mockUpdateDetectionContext).toHaveBeenLastCalledWith({
      scaleActive: true,
      scaleId: "major_scale",
      rootKey: "A",
      stringRange: null,
    });
    // View-local only: Scale Explorer store must remain untouched.
    expect(useScaleSelectionStore.getState().scaleId).toBe("minor_pentatonic");
    expect(useScaleSelectionStore.getState().selectedPosition).toBe(3);
  });

  it("persists device selection to settings and narrows StringRange with active-range-frame", async () => {
    const user = userEvent.setup();
    render(<AudioDetectionView />);

    await waitFor(() => expect(screen.getByLabelText("Input device")).toHaveValue("dev-1"));
    await user.selectOptions(screen.getByLabelText("Input device"), "dev-2");

    expect(mockUpdateSettings).toHaveBeenCalledWith({
      ...sampleSettings,
      audio: {
        ...sampleSettings.audio,
        inputDeviceId: "dev-2",
        inputDeviceName: "Scarlett Solo",
      },
    });

    await user.selectOptions(screen.getByLabelText("From string"), "3");
    await user.selectOptions(screen.getByLabelText("To string"), "4");

    await waitFor(() => {
      expect(mockUpdateDetectionContext).toHaveBeenLastCalledWith({
        scaleActive: false,
        scaleId: "",
        rootKey: "",
        stringRange: { min: 3, max: 4 },
      });
    });
    expect(screen.getByTestId("active-range-frame")).toBeInTheDocument();
  });

  it("shows actionable error banners and graceful empty-device state", async () => {
    mockListInputDevices.mockResolvedValueOnce([]);
    render(<AudioDetectionView />);

    expect(await screen.findByText(/No audio input devices/i)).toBeInTheDocument();

    act(() => {
      eventHandlers.get("audio:status")?.({
        data: {
          status: "error",
          deviceId: "",
          deviceName: "",
          sampleRate: 0,
          channels: 0,
          errorCode: "permission_denied",
          errorMessage: "microphone permission denied",
          warningMessage: "",
        },
      });
    });

    expect(await screen.findByRole("alert")).toHaveTextContent(/microphone/i);
    expect(screen.getByRole("button", { name: "Retry" })).toBeInTheDocument();
  });

  it("refetches scale projection when tuning or fretCount changes while Compare with Scale is active", async () => {
    const user = userEvent.setup();
    render(<AudioDetectionView />);

    await waitFor(() => expect(mockListScales).toHaveBeenCalled());
    await user.click(screen.getByRole("switch", { name: /Compare with Scale/i }));

    await waitFor(() => expect(mockGetFretboardProjection).toHaveBeenCalledTimes(1));

    const dropDProjection = {
      ...sampleProjection,
      tuningId: "drop_d",
      tuningName: "Drop D",
      fretCount: 24,
      strings: [
        { number: 1, openPitchMidi: 64, label: "e" },
        { number: 2, openPitchMidi: 59, label: "B" },
        { number: 3, openPitchMidi: 55, label: "G" },
        { number: 4, openPitchMidi: 50, label: "D" },
        { number: 5, openPitchMidi: 45, label: "A" },
        { number: 6, openPitchMidi: 38, label: "D" },
      ],
    };
    mockGetFretboardProjection.mockResolvedValueOnce(dropDProjection);

    act(() => {
      useSettingsStore.setState({
        settings: {
          ...sampleSettings,
          fretboard: {
            ...sampleSettings.fretboard,
            tuningId: "drop_d",
            fretCount: 24,
          },
        },
        tunings: [
          { id: "drop_d", name: "Drop D", stringCount: 6, labels: ["D", "A", "D", "G", "B", "e"] },
        ],
      });
    });

    await waitFor(() => expect(mockGetFretboardProjection).toHaveBeenCalledTimes(2));
    const labels = screen.getByTestId("fretboard-string-labels");
    expect(labels.textContent).toBe("eBGDAD");
  });
});
