import { act, render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { beforeEach, describe, expect, it, vi } from "vitest";
import App from "@app/App";
import { useNavigationStore } from "@stores/useNavigationStore";
import { useSettingsStore } from "@stores/useSettingsStore";
import { useSystemStore } from "@stores/useSystemStore";

const mockGetAppInfo = vi.fn();
const mockGetSettings = vi.fn();
const mockUpdateSettings = vi.fn();
const mockResetSettings = vi.fn();
const mockListTunings = vi.fn();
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

describe("App shell", () => {
  beforeEach(() => {
    mockGetAppInfo.mockReset();
    mockGetSettings.mockReset();
    mockUpdateSettings.mockReset();
    mockResetSettings.mockReset();
    mockListTunings.mockReset();
    mockEventsOn.mockReset();
    mockUnsubscribe.mockReset();
    mockEventsOn.mockReturnValue(mockUnsubscribe);
    mockGetSettings.mockResolvedValue(sampleSettings);
    mockListTunings.mockResolvedValue(sampleTunings);
    document.documentElement.style.fontSize = "";

    useNavigationStore.setState({
      activeModule: "dashboard",
      isSidebarCollapsed: false,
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
  });

  it("renders Fretless brand, all 6 modules, and updates active page on click", async () => {
    const user = userEvent.setup();
    mockGetAppInfo.mockResolvedValue(sampleInfo);

    render(<App />);

    expect(screen.getByText("Fretless")).toBeInTheDocument();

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

    const dashboardBtn = screen.getByRole("button", { name: "Dashboard" });
    expect(dashboardBtn).toHaveAttribute("aria-current", "page");

    const scaleBtn = screen.getByRole("button", { name: "Scale Explorer" });
    await user.click(scaleBtn);

    expect(scaleBtn).toHaveAttribute("aria-current", "page");
    expect(dashboardBtn).not.toHaveAttribute("aria-current");
    expect(
      screen.getByRole("heading", { level: 1, name: "Scale Explorer" })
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

  it("displays loading state then backend diagnostics when IPC resolves", async () => {
    let resolveInfo!: (value: typeof sampleInfo) => void;
    mockGetAppInfo.mockReturnValue(
      new Promise<typeof sampleInfo>((resolve) => {
        resolveInfo = resolve;
      })
    );

    render(<App />);

    expect(screen.getByRole("status")).toHaveTextContent("Connecting...");
    expect(
      screen.getByText("Connecting to the Go backend service...")
    ).toBeInTheDocument();

    resolveInfo(sampleInfo);

    expect(await screen.findByText("go1.27.5")).toBeInTheDocument();
    expect(screen.getByText("windows/amd64")).toBeInTheDocument();
    expect(screen.getByText("0.1.0")).toBeInTheDocument();
    expect(screen.getByText("ok")).toBeInTheDocument();
    expect(screen.getByText(/connected/i)).toBeInTheDocument();
  });

  it("displays error state with retry button and recovers when retried", async () => {
    const user = userEvent.setup();
    mockGetAppInfo
      .mockRejectedValueOnce(new Error("Bridge offline"))
      .mockResolvedValueOnce(sampleInfo);

    render(<App />);

    expect(await screen.findByText("Bridge offline")).toBeInTheDocument();
    expect(screen.getByText(/backend error/i)).toBeInTheDocument();

    await user.click(screen.getByRole("button", { name: /retry/i }));

    expect(await screen.findByText("go1.27.5")).toBeInTheDocument();
    expect(mockGetAppInfo).toHaveBeenCalledTimes(2);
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
