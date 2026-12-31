import { create } from "zustand";
import {
  type AppSettingsDTO,
  SettingsService,
  type TuningSummaryDTO,
} from "@bindings/fretless/internal/delivery/wails";

export type { AppSettingsDTO, TuningSummaryDTO };

export type SettingsLoadStatus = "idle" | "loading" | "ready" | "error";
export type SettingsSaveStatus = "idle" | "saving" | "saved" | "error";

interface SettingsState {
  settings: AppSettingsDTO | null;
  tunings: TuningSummaryDTO[];
  loadStatus: SettingsLoadStatus;
  saveStatus: SettingsSaveStatus;
  errorMessage: string | null;
  loadSettings: () => Promise<void>;
  saveSettings: (next: AppSettingsDTO) => Promise<boolean>;
  resetSettings: () => Promise<boolean>;
  applyExternalUpdate: (next: AppSettingsDTO) => void;
  clearSaveStatus: () => void;
}

function applyUIScale(uiScale: number): void {
  if (typeof document === "undefined") {
    return;
  }
  const pct = Math.round(uiScale * 10000) / 100;
  document.documentElement.style.fontSize = `${pct}%`;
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

export const useSettingsStore = create<SettingsState>((set) => ({
  settings: null,
  tunings: [],
  loadStatus: "idle",
  saveStatus: "idle",
  errorMessage: null,

  loadSettings: async () => {
    set({ loadStatus: "loading", errorMessage: null });

    try {
      const [settings, tunings] = await Promise.all([
        SettingsService.GetSettings(),
        SettingsService.ListTunings(),
      ]);
      applyUIScale(settings.appearance.uiScale);
      set({
        settings,
        tunings: tunings ?? [],
        loadStatus: "ready",
        errorMessage: null,
      });
    } catch (error) {
      set({
        loadStatus: "error",
        errorMessage: extractErrorMessage(
          error,
          "Unable to load settings from the backend."
        ),
      });
    }
  },

  saveSettings: async (next) => {
    set({ saveStatus: "saving", errorMessage: null });

    try {
      const saved = await SettingsService.UpdateSettings(next);
      applyUIScale(saved.appearance.uiScale);
      set({
        settings: saved,
        saveStatus: "saved",
        errorMessage: null,
      });
      return true;
    } catch (error) {
      set({
        saveStatus: "error",
        errorMessage: extractErrorMessage(
          error,
          "Unable to save settings."
        ),
      });
      return false;
    }
  },

  resetSettings: async () => {
    set({ saveStatus: "saving", errorMessage: null });

    try {
      const defaults = await SettingsService.ResetSettings();
      applyUIScale(defaults.appearance.uiScale);
      set({
        settings: defaults,
        saveStatus: "saved",
        errorMessage: null,
      });
      return true;
    } catch (error) {
      set({
        saveStatus: "error",
        errorMessage: extractErrorMessage(
          error,
          "Unable to reset settings."
        ),
      });
      return false;
    }
  },

  applyExternalUpdate: (next) => {
    applyUIScale(next.appearance.uiScale);
    set({
      settings: next,
      loadStatus: "ready",
      errorMessage: null,
    });
  },

  clearSaveStatus: () => set({ saveStatus: "idle", errorMessage: null }),
}));
