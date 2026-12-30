import { create } from "zustand";

export type ModuleId =
  | "dashboard"
  | "scale-explorer"
  | "pattern-trainer"
  | "fretboard-trainer"
  | "audio-detection"
  | "settings";

export interface NavModule {
  id: ModuleId;
  label: string;
  description: string;
}

export const NAV_MODULES: readonly NavModule[] = [
  {
    id: "dashboard",
    label: "Dashboard",
    description: "Recent scales, practice sessions, and progress overview.",
  },
  {
    id: "scale-explorer",
    label: "Scale Explorer",
    description: "Interactive fretboard visualization across keys and positions.",
  },
  {
    id: "pattern-trainer",
    label: "Pattern Trainer",
    description: "Guided scale shape drills and position recognition practice.",
  },
  {
    id: "fretboard-trainer",
    label: "Fretboard Trainer",
    description: "Note, scale degree, and interval recall exercises.",
  },
  {
    id: "audio-detection",
    label: "Audio Detection",
    description: "Real-time monophonic pitch detection mapped to the fretboard.",
  },
  {
    id: "settings",
    label: "Settings",
    description: "Tuning, fretboard display, audio input, and practice preferences.",
  },
];

interface NavigationState {
  activeModule: ModuleId;
  isSidebarCollapsed: boolean;
  setActiveModule: (moduleId: ModuleId) => void;
  toggleSidebar: () => void;
}

export const useNavigationStore = create<NavigationState>((set) => ({
  activeModule: "scale-explorer",
  isSidebarCollapsed: false,
  setActiveModule: (activeModule) => set({ activeModule }),
  toggleSidebar: () =>
    set((state) => ({ isSidebarCollapsed: !state.isSidebarCollapsed })),
}));
