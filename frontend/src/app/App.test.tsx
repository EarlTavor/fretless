import { act, render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { beforeEach, describe, expect, it, vi } from "vitest";
import App from "@app/App";
import { useNavigationStore } from "@stores/useNavigationStore";
import { useScaleSelectionStore } from "@stores/useScaleSelectionStore";
import { useSettingsStore } from "@stores/useSettingsStore";
import { useSystemStore } from "@stores/useSystemStore";

const mockGetAppInfo = vi.fn();
const mockGetSettings = vi.fn();
const mockUpdateSettings = vi.fn();
const mockResetSettings = vi.fn();
const mockListTunings = vi.fn();
const mockListScales = vi.fn();
const mockListRootKeys = vi.fn();
const mockListTeachingSystems = vi.fn();
const mockGetFretboardProjection = vi.fn();
const mockRecordScaleStudy = vi.fn();
const mockGetSummary = vi.fn();
const mockGetPatternView = vi.fn();
const mockGetPositionConnection = vi.fn();
const mockListInputDevices = vi.fn();
const mockStartDetection = vi.fn();
const mockStopDetection = vi.fn();
const mockUpdateDetectionContext = vi.fn();
const mockGetStatus = vi.fn();
const mockEventsOn = vi.fn();
const mockUnsubscribe = vi.fn();

vi.mock("@wailsio/runtime", () => ({
  Events: {
    On: (...args: unknown[]) => mockEventsOn(...args),
  },
}));

vi.mock("@bindings/fretless/internal/delivery/wails", () => ({
  SystemService: {
    GetAppInfo: () => mockGetAppInfo(),
  },
  SettingsService: {
    GetSettings: () => mockGetSettings(),
    UpdateSettings: (req: unknown) => mockUpdateSettings(req),
    ResetSettings: () => mockResetSettings(),
    ListTunings: () => mockListTunings(),
  },
  ScaleService: {
    ListScales: () => mockListScales(),
    ListRootKeys: () => mockListRootKeys(),
    ListTeachingSystems: (scaleId: string) => mockListTeachingSystems(scaleId),
    GetFretboardProjection: (req: unknown) => mockGetFretboardProjection(req),
    RecordScaleStudy: (req: unknown) => mockRecordScaleStudy(req),
  },
  DashboardService: {
    GetSummary: () => mockGetSummary(),
  },
  PracticeService: {
    GetPatternView: (req: unknown) => mockGetPatternView(req),
    GetPositionConnection: (req: unknown) => mockGetPositionConnection(req),
    StartPatternSession: vi.fn(),
    StartFretboardExercise: vi.fn(),
    SubmitExerciseAnswer: vi.fn(),
    CompleteSession: vi.fn(),
    AbandonSession: vi.fn(),
  },
  AudioService: {
    ListInputDevices: () => mockListInputDevices(),
    StartDetection: (req: unknown) => mockStartDetection(req),
    StopDetection: () => mockStopDetection(),
    UpdateDetectionContext: (req: unknown) => mockUpdateDetectionContext(req),
    GetStatus: () => mockGetStatus(),
  },
}));

const sampleInfo = {
  name: "Fretless",
  version: "0.1.0",
  goVersion: "go1.27.5",
  os: "windows",
  arch: "amd64",
  status: "ok",
};

const sampleSettings = {
  fretboard: {
    fretCount: 22,
    tuningId: "standard_6",
    defaultLabelMode: "note",
    defaultViewMode: "full",
    preferredAccidental: "auto",
  },
  audio: {
    inputDeviceId: "",
    inputDeviceName: "",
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

const sampleTunings = [
  {
    id: "standard_6",
    name: "Standard (E)",
    stringCount: 6,
    labels: ["E", "A", "D", "G", "B", "e"],
  },
];

const sampleProjection = {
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
  strings: [
    { number: 1, openPitchMidi: 64, label: "e" },
    { number: 2, openPitchMidi: 59, label: "B" },
    { number: 3, openPitchMidi: 55, label: "G" },
    { number: 4, openPitchMidi: 50, label: "D" },
    { number: 5, openPitchMidi: 45, label: "A" },
    { number: 6, openPitchMidi: 40, label: "E" },
  ],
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
  positions: [],
  notes: [],
};

describe("App shell", () => {
  beforeEach(() => {
    mockGetAppInfo.mockReset();
    mockGetSettings.mockReset();
    mockUpdateSettings.mockReset();
    mockResetSettings.mockReset();
    mockListTunings.mockReset();
    mockListScales.mockReset();
    mockListRootKeys.mockReset();
    mockListTeachingSystems.mockReset();
    mockGetFretboardProjection.mockReset();
    mockRecordScaleStudy.mockReset();
    mockGetSummary.mockReset();
    mockGetPatternView.mockReset();
    mockGetPositionConnection.mockReset();
    mockListInputDevices.mockReset().mockResolvedValue([
      { id: "dev-1", name: "USB Guitar", isDefault: true, maxChannels: 1, supportedRates: [44100] },
    ]);
    mockStartDetection.mockReset();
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
    mockEventsOn.mockReset();
    mockUnsubscribe.mockReset();
    mockEventsOn.mockReturnValue(mockUnsubscribe);
    mockGetSettings.mockResolvedValue(sampleSettings);
    mockListTunings.mockResolvedValue(sampleTunings);
    mockListScales.mockResolvedValue([
      {
        id: "minor_pentatonic",
        name: "Minor Pentatonic",
        category: "pentatonic",
        formula: "1 - b3 - 4 - 5 - b7",
        stepPattern: "m3 - W - W - m3 - W",
        description: "Five-note minor scale.",
        noteCount: 5,
      },
    ]);
    mockListRootKeys.mockResolvedValue([{ value: "A", label: "A", pitchClass: 9 }]);
    mockListTeachingSystems.mockResolvedValue([
      {
        id: "pentatonic_5pos",
        name: "5-Position Pentatonic",
        description: "5 boxes",
        compatibleWithActiveTuning: true,
        incompatibilityReason: "",
      },
    ]);
    mockGetFretboardProjection.mockResolvedValue(sampleProjection);
    mockRecordScaleStudy.mockResolvedValue(undefined);
    mockGetSummary.mockResolvedValue({
      totalPracticeDurationSec: 0,
      totalCompletedSessions: 0,
      totalQuestionsAnswered: 0,
      totalCorrectAnswers: 0,
      overallAccuracy: 0,
      categoryAccuracies: [],
      recentScales: [],
      recentSessions: [],
      quickResumeTarget: null,
    });
    mockGetPatternView.mockResolvedValue({
      positionsAvailable: true,
      positionsUnavailableReason: "",
      stage: 1,
      suppressAnswerHints: false,
      projection: sampleProjection,
    });
    document.documentElement.style.fontSize = "";

    useNavigationStore.setState({
      activeModule: "scale-explorer",
      isSidebarCollapsed: false,
      resumePayload: null,
    });
    useSystemStore.setState({
      appInfo: null,
      status: "idle",
      errorMessage: null,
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

  it("renders Fretless brand, lands on Scale Explorer, and updates active page on click", async () => {
    const user = userEvent.setup();
    mockGetAppInfo.mockResolvedValue(sampleInfo);

    render(<App />);

    expect(screen.getByText("Fretless")).toBeInTheDocument();
    expect(
      screen.getByLabelText("Primary navigation").querySelector('svg[viewBox="0 0 32 32"]')
    ).toBeInTheDocument();
    expect(await screen.findByLabelText("Scale")).toBeInTheDocument();

    const navLabels = [
      "Dashboard",
      "Scale Explorer",
      "Pattern Trainer",
      "Fretboard Trainer",
      "Audio Detection",
      "Settings",
    ];
    for (const label of navLabels) {
      expect(screen.getByRole("button", { name: label })).toBeInTheDocument();
    }

    const scaleBtn = screen.getByRole("button", { name: "Scale Explorer" });
    expect(scaleBtn).toHaveAttribute("aria-current", "page");

    const dashboardBtn = screen.getByRole("button", { name: "Dashboard" });
    await user.click(dashboardBtn);

    expect(dashboardBtn).toHaveAttribute("aria-current", "page");
    expect(scaleBtn).not.toHaveAttribute("aria-current");
    expect(
      screen.getByRole("heading", { level: 1, name: "Dashboard" })
    ).toBeInTheDocument();
  });

  it("toggles sidebar collapse state accessibly", async () => {
    const user = userEvent.setup();
    mockGetAppInfo.mockResolvedValue(sampleInfo);

    render(<App />);

    const toggle = screen.getByRole("button", { name: /collapse sidebar/i });
    expect(toggle).toHaveAttribute("aria-expanded", "true");

    await user.click(toggle);

    expect(
      screen.getByRole("button", { name: /expand sidebar/i })
    ).toHaveAttribute("aria-expanded", "false");
  });

  it("routes Audio Detection to AudioDetectionView and reflects AppHeader backend status", async () => {
    const user = userEvent.setup();
    let resolveInfo!: (value: typeof sampleInfo) => void;
    mockGetAppInfo.mockReturnValue(
      new Promise<typeof sampleInfo>((resolve) => {
        resolveInfo = resolve;
      })
    );

    render(<App />);
    await user.click(screen.getByRole("button", { name: "Audio Detection" }));

    expect(screen.getByRole("status")).toHaveTextContent("Connecting...");
    expect(
      await screen.findByRole("button", { name: "Start Detection" })
    ).toBeInTheDocument();

    resolveInfo(sampleInfo);

    expect(await screen.findByText(/connected/i)).toBeInTheDocument();
  });

  it("shows Backend Error badge in AppHeader when GetAppInfo rejects", async () => {
    mockGetAppInfo.mockRejectedValueOnce(new Error("Bridge offline"));

    render(<App />);

    expect(await screen.findByText(/backend error/i)).toBeInTheDocument();
  });

  it("routes Pattern Trainer and Fretboard Trainer modules to real views", async () => {
    const user = userEvent.setup();
    mockGetAppInfo.mockResolvedValue(sampleInfo);

    render(<App />);

    await user.click(screen.getByRole("button", { name: "Pattern Trainer" }));
    expect(await screen.findByRole("radio", { name: "Learning" })).toBeInTheDocument();

    await user.click(screen.getByRole("button", { name: "Fretboard Trainer" }));
    expect(await screen.findByRole("heading", { level: 2, name: /Configure Fretboard Exercise/i })).toBeInTheDocument();
  });

  it("routes Settings module to SettingsView and applies live settings:updated uiScale", async () => {
    const user = userEvent.setup();
    mockGetAppInfo.mockResolvedValue(sampleInfo);

    render(<App />);

    await user.click(screen.getByRole("button", { name: "Settings" }));

    expect(
      await screen.findByRole("heading", { level: 2, name: "Fretboard" })
    ).toBeInTheDocument();
    expect(
      screen.getByRole("heading", { level: 2, name: "Appearance" })
    ).toBeInTheDocument();

    const listener = mockEventsOn.mock.calls.find(
      (call) => call[0] === "settings:updated"
    )?.[1] as ((event: { data: typeof sampleSettings }) => void) | undefined;
    expect(listener).toBeDefined();

    act(() => {
      listener?.({
        data: { ...sampleSettings, appearance: { uiScale: 1.25 } },
      });
    });

    expect(document.documentElement.style.fontSize).toBe("125%");
  });
});
