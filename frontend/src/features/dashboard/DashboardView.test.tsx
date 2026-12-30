import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { beforeEach, describe, expect, it, vi } from "vitest";
import { useNavigationStore } from "@stores/useNavigationStore";
import { DashboardView } from "./components/DashboardView";

const mockGetSummary = vi.fn();

vi.mock("@bindings/fretless/internal/delivery/wails", () => ({
  DashboardService: {
    GetSummary: () => mockGetSummary(),
  },
}));

describe("DashboardView", () => {
  beforeEach(() => {
    mockGetSummary.mockReset();
    useNavigationStore.setState({
      activeModule: "dashboard",
      resumePayload: null,
    });
  });

  it("renders welcoming empty state with dash accuracy when no data exists", async () => {
    mockGetSummary.mockResolvedValue({
      totalPracticeDurationSec: 0,
      totalCompletedSessions: 0,
      totalQuestionsAnswered: 0,
      totalCorrectAnswers: 0,
      overallAccuracy: 0,
      categoryAccuracies: [
        { category: "note_id", label: "Note ID", totalCount: 0, correctCount: 0, accuracy: 0 },
        { category: "find_note", label: "Find the Note", totalCount: 0, correctCount: 0, accuracy: 0 },
        { category: "scale_id", label: "Scale ID", totalCount: 0, correctCount: 0, accuracy: 0 },
        { category: "degree_id", label: "Scale Degree ID", totalCount: 0, correctCount: 0, accuracy: 0 },
      ],
      recentScales: [],
      recentSessions: [],
      quickResumeTarget: null,
    });

    render(<DashboardView />);
    expect((await screen.findAllByText("—")).length).toBe(5);
    expect(screen.getByText(/No recently studied scales yet/i)).toBeInTheDocument();
    expect(screen.getByText(/No completed practice sessions yet/i)).toBeInTheDocument();
  });

  it("renders quick resume, stats, recent scales and sessions with working actions", async () => {
    const user = userEvent.setup();
    mockGetSummary.mockResolvedValue({
      totalPracticeDurationSec: 90,
      totalCompletedSessions: 1,
      totalQuestionsAnswered: 10,
      totalCorrectAnswers: 8,
      overallAccuracy: 0.8,
      categoryAccuracies: [
        { category: "note_id", label: "Note ID", totalCount: 0, correctCount: 0, accuracy: 0 },
        { category: "find_note", label: "Find the Note", totalCount: 10, correctCount: 8, accuracy: 0.8 },
        { category: "scale_id", label: "Scale ID", totalCount: 0, correctCount: 0, accuracy: 0 },
        { category: "degree_id", label: "Scale Degree ID", totalCount: 0, correctCount: 0, accuracy: 0 },
      ],
      recentScales: [
        {
          scaleId: "minor_pentatonic",
          scaleName: "Minor Pentatonic",
          rootKey: "A",
          teachingSystemId: "pentatonic_5pos",
          teachingSystemName: "5-Position Pentatonic",
          lastStudiedAt: "2026-12-30T15:00:00.000Z",
        },
      ],
      recentSessions: [
        {
          id: "s1",
          module: "fretboard_trainer",
          category: "find_note",
          scaleId: "",
          scaleName: "",
          rootKey: "",
          teachingSystemId: "",
          positionIndex: 0,
          difficulty: "beginner",
          status: "completed",
          startedAt: "2026-12-30T14:58:00.000Z",
          endedAt: "2026-12-30T14:59:30.000Z",
          durationSec: 90,
          totalQuestions: 10,
          correctCount: 8,
          accuracy: 0.8,
        },
      ],
      quickResumeTarget: {
        kind: "scale",
        label: "A Minor Pentatonic",
        subtitle: "5-Position Pentatonic",
        timestamp: "2026-12-30T15:00:00.000Z",
        scaleId: "minor_pentatonic",
        rootKey: "A",
        teachingSystemId: "pentatonic_5pos",
        module: "",
        category: "",
        difficulty: "",
        positionIndex: 0,
      },
    });

    render(<DashboardView />);
    expect(await screen.findByText("1m 30s")).toBeInTheDocument();
    expect(screen.getAllByText("80%").length).toBeGreaterThanOrEqual(1);

    await user.click(screen.getByRole("button", { name: /practice again/i }));
    expect(useNavigationStore.getState().activeModule).toBe("fretboard-trainer");
    expect(useNavigationStore.getState().resumePayload).toEqual({
      kind: "fretboard-trainer",
      category: "find_note",
      difficulty: "beginner",
    });
  });

  it("displays error banner with retry and recovers", async () => {
    const user = userEvent.setup();
    mockGetSummary
      .mockRejectedValueOnce(new Error("Database unavailable"))
      .mockResolvedValueOnce({
        totalPracticeDurationSec: 0,
        totalCompletedSessions: 0,
        totalQuestionsAnswered: 0,
        totalCorrectAnswers: 0,
        overallAccuracy: 0,
        categoryAccuracies: [],
        recentScales: [],
        recentSessions: [],
        quickResumeTarget: null,
      });

    render(<DashboardView />);
    expect(await screen.findByText("Database unavailable")).toBeInTheDocument();
    await user.click(screen.getByRole("button", { name: /retry/i }));
    expect(await screen.findByText("—")).toBeInTheDocument();
    expect(mockGetSummary).toHaveBeenCalledTimes(2);
  });
});
