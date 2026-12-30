import { act, render, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { beforeEach, describe, expect, it, vi } from "vitest";
import { SettingsView } from "@features/settings";
import { useSettingsStore } from "@stores/useSettingsStore";

const mockGetSettings = vi.fn();
const mockUpdateSettings = vi.fn();
const mockResetSettings = vi.fn();
const mockListTunings = vi.fn();
const mockListInputDevices = vi.fn();
const mockStartDetection = vi.fn();
const mockStopDetection = vi.fn();
const mockGetStatus = vi.fn();
const mockUnsubscribe = vi.fn();

const eventHandlers = new Map<string, (event: { data: unknown }) => void>();

vi.mock("@wailsio/runtime", () => ({
  Events: {
    On: (name: string, cb: (event: { data: unknown }) => void) => {
      eventHandlers.set(name, cb);
      return mockUnsubscribe;
    },
  },
}));

vi.mock("@bindings/fretless/internal/delivery/wails", () => ({
  SettingsService: {
    GetSettings: () => mockGetSettings(),
    UpdateSettings: (req: unknown) => mockUpdateSettings(req),
    ResetSettings: () => mockResetSettings(),
    ListTunings: () => mockListTunings(),
  },
  AudioService: {
    ListInputDevices: () => mockListInputDevices(),
    StartDetection: (req: unknown) => mockStartDetection(req),
    StopDetection: () => mockStopDetection(),
    GetStatus: () => mockGetStatus(),
  },
}));

const defaultSettings = {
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

const tunings = [
  {
    id: "standard_6",
    name: "Standard (E)",
    stringCount: 6,
    labels: ["E", "A", "D", "G", "B", "e"],
  },
  {
    id: "drop_d",
    name: "Drop D",
    stringCount: 6,
    labels: ["D", "A", "D", "G", "B", "e"],
  },
];

const devices = [
  { id: "dev-1", name: "Tank-G", isDefault: true, maxChannels: 2, supportedRates: [44100] },
  { id: "dev-2", name: "Scarlett Solo", isDefault: false, maxChannels: 2, supportedRates: [48000] },
];

describe("SettingsView", () => {
  beforeEach(() => {
    eventHandlers.clear();
    mockGetSettings.mockReset();
    mockUpdateSettings.mockReset();
    mockResetSettings.mockReset();
    mockListTunings.mockReset();
    mockListInputDevices.mockReset().mockResolvedValue(devices);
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
    mockUnsubscribe.mockReset();
    document.documentElement.style.fontSize = "";
    useSettingsStore.setState({
      settings: defaultSettings,
      tunings,
      loadStatus: "ready",
      saveStatus: "idle",
      errorMessage: null,
    });
  });

  it("renders all 4 dark-only sections with live audio controls enabled and no Phase 5 placeholder", async () => {
    render(<SettingsView />);

    expect(
      screen.getByRole("heading", { level: 2, name: "Fretboard" })
    ).toBeInTheDocument();
    expect(
      screen.getByRole("heading", { level: 2, name: "Audio" })
    ).toBeInTheDocument();
    expect(
      screen.getByRole("heading", { level: 2, name: "Practice" })
    ).toBeInTheDocument();
    expect(
      screen.getByRole("heading", { level: 2, name: "Appearance" })
    ).toBeInTheDocument();

    const deviceSelect = await screen.findByLabelText("Input device");
    expect(deviceSelect).toBeEnabled();
    expect(screen.getByRole("button", { name: "Refresh" })).toBeEnabled();
    expect(screen.getByRole("button", { name: "Test Input" })).toBeEnabled();
    expect(screen.queryByText(/Phase 5/i)).toBeNull();
    expect(screen.getByText(/Dark mode only/i)).toBeInTheDocument();
    expect(screen.queryByRole("switch", { name: /light mode|theme/i })).toBeNull();
  });

  it("supports Test Input live dBFS meter, clipping, mid-test draft device restart, and auto-stop on unmount", async () => {
    const user = userEvent.setup();
    const { unmount } = render(<SettingsView />);

    await waitFor(() => expect(mockListInputDevices).toHaveBeenCalledTimes(1));

    await user.click(screen.getByRole("button", { name: "Test Input" }));
    expect(mockStartDetection).toHaveBeenCalledWith({
      deviceId: "",
      fallbackDeviceName: "",
      context: { scaleActive: false, scaleId: "", rootKey: "", stringRange: null },
    });

    expect(await screen.findByRole("button", { name: "Stop Test" })).toBeInTheDocument();

    act(() => {
      eventHandlers.get("audio:level")?.({
        data: { rms: 0.99, db: -0.5, clipped: true },
      });
    });

    expect(screen.getByText("-0.5 dBFS")).toBeInTheDocument();
    expect(screen.getByTestId("settings-clipping-badge")).toBeInTheDocument();
    expect(screen.getByTestId("settings-threshold-marker")).toBeInTheDocument();

    // Switching draft device while Test Input is running restarts onto the new device immediately.
    await user.selectOptions(screen.getByLabelText("Input device"), "dev-2");
    await waitFor(() => {
      expect(mockStartDetection).toHaveBeenLastCalledWith({
        deviceId: "dev-2",
        fallbackDeviceName: "Scarlett Solo",
        context: { scaleActive: false, scaleId: "", rootKey: "", stringRange: null },
      });
    });
    expect(screen.getByText(/unsaved/i)).toBeInTheDocument();

    unmount();
    expect(mockStopDetection).toHaveBeenCalled();
  });

  it("edits draft values including audio device id/name, saves changes, and updates root fontSize", async () => {
    const user = userEvent.setup();
    const expectedSaved = {
      ...defaultSettings,
      fretboard: {
        ...defaultSettings.fretboard,
        tuningId: "drop_d",
      },
      audio: {
        ...defaultSettings.audio,
        inputDeviceId: "dev-1",
        inputDeviceName: "Tank-G",
      },
      practice: {
        ...defaultSettings.practice,
        strictSpelling: true,
      },
      appearance: {
        uiScale: 1.25,
      },
    };
    mockUpdateSettings.mockResolvedValue(expectedSaved);

    render(<SettingsView />);

    await waitFor(() => expect(screen.getByRole("option", { name: /Tank-G/ })).toBeInTheDocument());

    const saveButton = screen.getByRole("button", { name: "Save Changes" });
    const cancelButton = screen.getByRole("button", { name: "Cancel" });
    expect(saveButton).toBeDisabled();
    expect(cancelButton).toBeDisabled();

    await user.selectOptions(screen.getByLabelText("Guitar tuning"), "drop_d");
    await user.selectOptions(screen.getByLabelText("Input device"), "dev-1");
    await user.click(screen.getByRole("switch", { name: /Strict spelling/i }));
    await user.click(screen.getByRole("radio", { name: "125%" }));

    expect(saveButton).toBeEnabled();
    expect(cancelButton).toBeEnabled();
    expect(document.documentElement.style.fontSize).toBe("");

    await user.click(saveButton);

    expect(mockUpdateSettings).toHaveBeenCalledWith(expectedSaved);
    expect(document.documentElement.style.fontSize).toBe("125%");
    expect(await screen.findByRole("status")).toHaveTextContent(/saved/i);
  });

  it("reverts draft changes when Cancel is clicked", async () => {
    const user = userEvent.setup();
    render(<SettingsView />);

    const tuningSelect = screen.getByLabelText(
      "Guitar tuning"
    ) as HTMLSelectElement;
    await user.selectOptions(tuningSelect, "drop_d");
    expect(tuningSelect.value).toBe("drop_d");

    await user.click(screen.getByRole("button", { name: "Cancel" }));
    expect(tuningSelect.value).toBe("standard_6");
  });

  it("calls ResetSettings when Reset to Defaults is clicked", async () => {
    const user = userEvent.setup();
    useSettingsStore.setState({
      settings: { ...defaultSettings, appearance: { uiScale: 1.1 } },
      tunings,
      loadStatus: "ready",
    });
    mockResetSettings.mockResolvedValue(defaultSettings);

    render(<SettingsView />);

    await user.click(screen.getByRole("button", { name: "Reset to Defaults" }));

    expect(mockResetSettings).toHaveBeenCalledTimes(1);
    expect(document.documentElement.style.fontSize).toBe("100%");
  });

  it("renders accessible error state with Retry when load fails", async () => {
    const user = userEvent.setup();
    mockGetSettings.mockResolvedValue(defaultSettings);
    mockListTunings.mockResolvedValue(tunings);

    useSettingsStore.setState({
      settings: null,
      tunings: [],
      loadStatus: "error",
      errorMessage: "Database locked",
    });

    render(<SettingsView />);

    expect(screen.getByText("Database locked")).toBeInTheDocument();
    await user.click(screen.getByRole("button", { name: /retry/i }));
    expect(mockGetSettings).toHaveBeenCalledTimes(1);
  });
});
