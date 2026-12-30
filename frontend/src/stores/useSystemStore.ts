import { create } from "zustand";
import {
  type AppInfoDTO,
  SystemService,
} from "@bindings/fretless/internal/delivery/wails";

export type SystemStatus = "idle" | "loading" | "ready" | "error";

interface SystemState {
  appInfo: AppInfoDTO | null;
  status: SystemStatus;
  errorMessage: string | null;
  fetchAppInfo: () => Promise<void>;
}

export const useSystemStore = create<SystemState>((set) => ({
  appInfo: null,
  status: "idle",
  errorMessage: null,
  fetchAppInfo: async () => {
    set({ status: "loading", errorMessage: null });

    try {
      const appInfo = await SystemService.GetAppInfo();
      set({ appInfo, status: "ready", errorMessage: null });
    } catch (error) {
      const message =
        error instanceof Error && error.message.trim().length > 0
          ? error.message
          : "Unable to reach the Go backend service.";
      set({ appInfo: null, status: "error", errorMessage: message });
    }
  },
}));
