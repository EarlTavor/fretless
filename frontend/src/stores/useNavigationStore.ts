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

export type ResumePayload =
  | {
      kind: "scale";
      scaleId: string;
      rootKey: string;
      teachingSystemId?: string;
      viewMode?: "position" | "full";
      positionIndex?: number;
    }
  | {
      kind: "pattern-trainer";
      scaleId: string;
      rootKey: string;
      teachingSystemId?: string;
      positionIndex?: number;
    }
  | {
      kind: "fretboard-trainer";
      category?: "note_id" | "find_note" | "scale_id" | "degree_id";
      difficulty?: "beginner" | "intermediate" | "advanced";
      scaleId?: string;
      rootKey?: string;
    };

interface NavigationState {
  activeModule: ModuleId;
  isSidebarCollapsed: boolean;
  resumePayload: ResumePayload | null;
  setActiveModule: (moduleId: ModuleId) => void;
  navigateWithResume: (moduleId: ModuleId, payload: ResumePayload) => void;
  consumeResumePayload: () => ResumePayload | null;
  toggleSidebar: () => void;
}

export const useNavigationStore = create<NavigationState>((set, get) => ({
  activeModule: "scale-explorer",
  isSidebarCollapsed: false,
  resumePayload: null,
  setActiveModule: (activeModule) => set({ activeModule }),
  navigateWithResume: (activeModule, resumePayload) =>
    set({ activeModule, resumePayload }),
  consumeResumePayload: () => {
    const current = get().resumePayload;
    if (current !== null) {
      set({ resumePayload: null });
    }
    return current;
  },
  toggleSidebar: () =>
    set((state) => ({ isSidebarCollapsed: !state.isSidebarCollapsed })),
}));
