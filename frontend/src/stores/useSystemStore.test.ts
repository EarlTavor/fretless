import { beforeEach, describe, expect, it, vi } from "vitest";
import { useSystemStore } from "@stores/useSystemStore";

const mockGetAppInfo = vi.fn();

vi.mock("@bindings/fretless/internal/delivery/wails", () => ({
  SystemService: {
    GetAppInfo: () => mockGetAppInfo(),
  },
}));

describe("useSystemStore", () => {
  beforeEach(() => {
    mockGetAppInfo.mockReset();
    useSystemStore.setState({
      appInfo: null,
      status: "idle",
      errorMessage: null,
    });
  });

  it("starts in idle state with no app info or error", () => {
    const state = useSystemStore.getState();
    expect(state.status).toBe("idle");
    expect(state.appInfo).toBeNull();
    expect(state.errorMessage).toBeNull();
  });

  it("transitions idle -> loading -> ready with backend app info", async () => {
    const payload = {
      name: "Fretless",
      version: "0.1.0",
      goVersion: "go1.27.5",
      os: "windows",
      arch: "amd64",
      status: "ok",
    };

    let resolvePromise!: (value: typeof payload) => void;
    mockGetAppInfo.mockReturnValue(
      new Promise<typeof payload>((resolve) => {
        resolvePromise = resolve;
      })
    );

    const request = useSystemStore.getState().fetchAppInfo();
    expect(useSystemStore.getState().status).toBe("loading");

    resolvePromise(payload);
    await request;

    const state = useSystemStore.getState();
    expect(state.status).toBe("ready");
    expect(state.appInfo).toEqual(payload);
    expect(state.errorMessage).toBeNull();
  });

  it("transitions idle -> loading -> error when backend call fails", async () => {
    mockGetAppInfo.mockRejectedValue(new Error("Wails bridge unavailable"));

    await useSystemStore.getState().fetchAppInfo();

    const state = useSystemStore.getState();
    expect(state.status).toBe("error");
    expect(state.appInfo).toBeNull();
    expect(state.errorMessage).toBe("Wails bridge unavailable");
  });
});
