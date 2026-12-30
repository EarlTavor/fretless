import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { beforeEach, describe, expect, it, vi } from "vitest";
import { SettingsView } from "@features/settings";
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

describe("SettingsView", () => {
  beforeEach(() => {
    mockGetSettings.mockReset();
    mockUpdateSettings.mockReset();
    mockResetSettings.mockReset();
    mockListTunings.mockReset();
    document.documentElement.style.fontSize = "";
    useSettingsStore.setState({
      settings: defaultSettings,
      tunings,
      loadStatus: "ready",
      saveStatus: "idle",
      errorMessage: null,
    });
  });

  it("renders all 4 dark-only sections including disabled Phase 5 audio controls", () => {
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

    expect(screen.getByLabelText("Input device")).toBeDisabled();
    expect(screen.getAllByText(/Phase 5/i).length).toBeGreaterThanOrEqual(1);
    expect(screen.getByText(/Dark mode only/i)).toBeInTheDocument();
    expect(screen.queryByRole("switch", { name: /light mode|theme/i })).toBeNull();
  });

  it("edits draft values, enables Save/Cancel, saves changes, and updates root fontSize", async () => {
    const user = userEvent.setup();
    const expectedSaved = {
      ...defaultSettings,
      fretboard: {
        ...defaultSettings.fretboard,
        tuningId: "drop_d",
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

    const saveButton = screen.getByRole("button", { name: "Save Changes" });
    const cancelButton = screen.getByRole("button", { name: "Cancel" });
    expect(saveButton).toBeDisabled();
    expect(cancelButton).toBeDisabled();

    await user.selectOptions(screen.getByLabelText("Guitar tuning"), "drop_d");
    await user.click(screen.getByRole("switch", { name: /Strict spelling/i }));
    await user.click(screen.getByRole("radio", { name: "125%" }));

    expect(saveButton).toBeEnabled();
    expect(cancelButton).toBeEnabled();
    // uiScale applies on save, not while drafting.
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
