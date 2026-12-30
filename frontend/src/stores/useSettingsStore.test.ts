import { beforeEach, describe, expect, it, vi } from "vitest";
import { useSettingsStore } from "@stores/useSettingsStore";

const mockGetSettings = vi.fn();
const mockUpdateSettings = vi.fn();
const mockResetSettings = vi.fn();
const mockListTunings = vi.fn();

vi.mock("@bindings/fretless/internal/delivery/wails", () => ({
  SettingsService: {
    GetSettings: () => mockGetSettings(),
    UpdateSettings: (req: unknown) => mockUpdateSettings(req),
    ResetSettings: () => mockResetSettings(),
    ListTunings: () => mockListTunings(),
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

const sampleTunings = [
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

describe("useSettingsStore", () => {
  beforeEach(() => {
    mockGetSettings.mockReset();
    mockUpdateSettings.mockReset();
    mockResetSettings.mockReset();
    mockListTunings.mockReset();
    document.documentElement.style.fontSize = "";
    useSettingsStore.setState({
      settings: null,
      tunings: [],
      loadStatus: "idle",
      saveStatus: "idle",
      errorMessage: null,
    });
  });

  it("loads settings and tunings in parallel and applies uiScale", async () => {
    const scaled = {
      ...defaultSettings,
      appearance: { uiScale: 1.1 },
    };
    mockGetSettings.mockResolvedValue(scaled);
    mockListTunings.mockResolvedValue(sampleTunings);

    await useSettingsStore.getState().loadSettings();

    const state = useSettingsStore.getState();
    expect(state.loadStatus).toBe("ready");
    expect(state.settings).toEqual(scaled);
    expect(state.tunings).toEqual(sampleTunings);
    expect(state.errorMessage).toBeNull();
    expect(document.documentElement.style.fontSize).toBe("110%");
  });

  it("enters error state when loadSettings fails", async () => {
    mockGetSettings.mockRejectedValue(new Error("SQLite unavailable"));
    mockListTunings.mockResolvedValue([]);

    await useSettingsStore.getState().loadSettings();

    const state = useSettingsStore.getState();
    expect(state.loadStatus).toBe("error");
    expect(state.errorMessage).toBe("SQLite unavailable");
  });

  it("saves settings, updates state, applies uiScale, and returns true", async () => {
    const next = {
      ...defaultSettings,
      fretboard: { ...defaultSettings.fretboard, tuningId: "drop_d" },
      appearance: { uiScale: 1.25 },
    };
    mockUpdateSettings.mockResolvedValue(next);

    const ok = await useSettingsStore.getState().saveSettings(next);

    expect(ok).toBe(true);
    const state = useSettingsStore.getState();
    expect(state.saveStatus).toBe("saved");
    expect(state.settings).toEqual(next);
    expect(document.documentElement.style.fontSize).toBe("125%");
  });

  it("sets saveStatus to error and returns false when saveSettings rejects", async () => {
    mockUpdateSettings.mockRejectedValue(new Error("invalid uiScale"));

    const ok = await useSettingsStore.getState().saveSettings(defaultSettings);

    expect(ok).toBe(false);
    const state = useSettingsStore.getState();
    expect(state.saveStatus).toBe("error");
    expect(state.errorMessage).toBe("invalid uiScale");
  });

  it("resets settings via backend RPC and applies default uiScale", async () => {
    useSettingsStore.setState({
      settings: { ...defaultSettings, appearance: { uiScale: 1.25 } },
      loadStatus: "ready",
    });
    document.documentElement.style.fontSize = "125%";
    mockResetSettings.mockResolvedValue(defaultSettings);

    const ok = await useSettingsStore.getState().resetSettings();

    expect(ok).toBe(true);
    expect(mockResetSettings).toHaveBeenCalledTimes(1);
    expect(useSettingsStore.getState().settings).toEqual(defaultSettings);
    expect(document.documentElement.style.fontSize).toBe("100%");
  });

  it("applies external settings:updated event immediately", () => {
    const next = {
      ...defaultSettings,
      appearance: { uiScale: 0.9 },
    };

    useSettingsStore.getState().applyExternalUpdate(next);

    expect(useSettingsStore.getState().settings).toEqual(next);
    expect(useSettingsStore.getState().loadStatus).toBe("ready");
    expect(document.documentElement.style.fontSize).toBe("90%");
  });
});
