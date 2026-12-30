import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { beforeEach, describe, expect, it, vi } from "vitest";
import App from "@app/App";
import { useNavigationStore } from "@stores/useNavigationStore";
import { useSystemStore } from "@stores/useSystemStore";

const mockGetAppInfo = vi.fn();

vi.mock("@bindings/fretless/internal/delivery/wails", () => ({
  SystemService: {
    GetAppInfo: () => mockGetAppInfo(),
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

describe("App shell", () => {
  beforeEach(() => {
    mockGetAppInfo.mockReset();
    useNavigationStore.setState({
      activeModule: "dashboard",
      isSidebarCollapsed: false,
    });
    useSystemStore.setState({
      appInfo: null,
      status: "idle",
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
});
