import { beforeEach, describe, expect, it } from "vitest";
import {
  type ModuleId,
  useNavigationStore,
} from "@stores/useNavigationStore";

describe("useNavigationStore", () => {
  beforeEach(() => {
    useNavigationStore.setState({
      activeModule: "scale-explorer",
      isSidebarCollapsed: false,
    });
  });

  it("defaults to scale-explorer with expanded sidebar", () => {
    const state = useNavigationStore.getState();
    expect(state.activeModule).toBe("scale-explorer");
    expect(state.isSidebarCollapsed).toBe(false);
  });

  it.each<ModuleId>([
    "dashboard",
    "scale-explorer",
    "pattern-trainer",
    "fretboard-trainer",
    "audio-detection",
    "settings",
  ])("switches active module to %s", (moduleId) => {
    useNavigationStore.getState().setActiveModule(moduleId);
    expect(useNavigationStore.getState().activeModule).toBe(moduleId);
  });

  it("toggles sidebar collapsed state", () => {
    useNavigationStore.getState().toggleSidebar();
    expect(useNavigationStore.getState().isSidebarCollapsed).toBe(true);

    useNavigationStore.getState().toggleSidebar();
    expect(useNavigationStore.getState().isSidebarCollapsed).toBe(false);
  });

  it("stores and consumes resume payload when navigating with resume", () => {
    useNavigationStore.getState().navigateWithResume("scale-explorer", {
      kind: "scale",
      scaleId: "major_scale",
      rootKey: "C",
      teachingSystemId: "caged",
      viewMode: "full",
      positionIndex: 2,
    });

    expect(useNavigationStore.getState().activeModule).toBe("scale-explorer");
    const payload = useNavigationStore.getState().consumeResumePayload();
    expect(payload).toEqual({
      kind: "scale",
      scaleId: "major_scale",
      rootKey: "C",
      teachingSystemId: "caged",
      viewMode: "full",
      positionIndex: 2,
    });
    expect(useNavigationStore.getState().consumeResumePayload()).toBeNull();
  });
});
