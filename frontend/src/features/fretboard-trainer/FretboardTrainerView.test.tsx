import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { beforeEach, describe, expect, it, vi } from "vitest";
import { useNavigationStore } from "@stores/useNavigationStore";
import { useSettingsStore } from "@stores/useSettingsStore";
import { FretboardTrainerView } from "./components/FretboardTrainerView";

const mockListScales = vi.fn();
const mockListRootKeys = vi.fn();
const mockStartFretboardExercise = vi.fn();
const mockSubmitExerciseAnswer = vi.fn();
const mockCompleteSession = vi.fn();
const mockAbandonSession = vi.fn();

vi.mock("@bindings/fretless/internal/delivery/wails", () => ({
  ScaleService: {
    ListScales: () => mockListScales(),
    ListRootKeys: () => mockListRootKeys(),
  },
  PracticeService: {
    StartFretboardExercise: (req: unknown) => mockStartFretboardExercise(req),
    SubmitExerciseAnswer: (req: unknown) => mockSubmitExerciseAnswer(req),
    CompleteSession: (id: string) => mockCompleteSession(id),
    AbandonSession: (id: string) => mockAbandonSession(id),
  },
}));

const stdStrings = [
  { number: 1, openPitchMidi: 64, label: "e" },
  { number: 2, openPitchMidi: 59, label: "B" },
  { number: 3, openPitchMidi: 55, label: "G" },
  { number: 4, openPitchMidi: 50, label: "D" },
  { number: 5, openPitchMidi: 45, label: "A" },
  { number: 6, openPitchMidi: 40, label: "E" },
];

describe("FretboardTrainerView", () => {
  beforeEach(() => {
    mockListScales.mockReset();
    mockListRootKeys.mockReset();
    mockStartFretboardExercise.mockReset();
    mockSubmitExerciseAnswer.mockReset();
    mockCompleteSession.mockReset();
    mockAbandonSession.mockReset();

    mockListScales.mockResolvedValue([
      { id: "minor_pentatonic", name: "Minor Pentatonic", category: "pentatonic", formula: "1 - b3 - 4 - 5 - b7", stepPattern: "", description: "", noteCount: 5 },
    ]);
    mockListRootKeys.mockResolvedValue([{ value: "A", label: "A", pitchClass: 9 }]);
    mockCompleteSession.mockResolvedValue({
      id: "ft-1",
      module: "fretboard_trainer",
      category: "note_id",
      scaleId: "",
      scaleName: "",
      rootKey: "",
      teachingSystemId: "",
      positionIndex: 0,
      difficulty: "beginner",
      status: "completed",
      startedAt: "2026-12-30T10:00:00.000Z",
      endedAt: "2026-12-30T10:01:00.000Z",
      durationSec: 60,
      totalQuestions: 1,
      correctCount: 1,
      accuracy: 1,
    });
    mockAbandonSession.mockResolvedValue({
      id: "ft-1",
      module: "fretboard_trainer",
      category: "find_note",
      scaleId: "",
      scaleName: "",
      rootKey: "",
      teachingSystemId: "",
      positionIndex: 0,
      difficulty: "beginner",
      status: "abandoned",
      startedAt: "2026-12-30T10:00:00.000Z",
      endedAt: "2026-12-30T10:00:10.000Z",
      durationSec: 10,
      totalQuestions: 0,
      correctCount: 0,
      accuracy: 0,
    });

    useNavigationStore.setState({
      activeModule: "fretboard-trainer",
      resumePayload: null,
    });
    useSettingsStore.setState({
      settings: {
        fretboard: { fretCount: 22, tuningId: "standard_6", defaultLabelMode: "note", defaultViewMode: "full", preferredAccidental: "auto" },
        audio: { inputDeviceId: "", inputDeviceName: "", channelMode: "auto", detectionThreshold: -45, referenceA4Hz: 440 },
        practice: { defaultDifficulty: "beginner", strictSpelling: false, defaultQuestionCount: 5 },
        appearance: { uiScale: 1 },
      },
      loadStatus: "ready",
    });
  });

  it("runs a note_id drill through completion summary and repeat", async () => {
    const user = userEvent.setup();
    mockStartFretboardExercise.mockResolvedValue({
      sessionId: "ft-1",
      module: "fretboard_trainer",
      category: "note_id",
      difficulty: "beginner",
      strictSpelling: false,
      scaleId: "",
      scaleName: "",
      rootKey: "",
      teachingSystemId: "",
      positionIndex: 0,
      totalQuestions: 1,
      tuningId: "standard_6",
      tuningName: "Standard (E)",
      strings: stdStrings,
      fretCount: 22,
      inlayFrets: [3, 5, 7, 9, 12],
      stringRange: { min: 1, max: 4 },
      fretRange: { min: 0, max: 5 },
      positionLocations: [],
      questions: [
        {
          index: 0,
          category: "note_id",
          promptText: "What note is at String 3, Fret 0?",
          targetLocation: { stringNumber: 3, fret: 0 },
          targetPitchLabel: "",
          targetDegreeLabel: "",
          stringRange: { min: 1, max: 4 },
          fretRange: { min: 0, max: 5 },
        },
      ],
    });
    mockSubmitExerciseAnswer.mockResolvedValue({
      questionIndex: 0,
      isCorrect: true,
      explanation: "Correct — that location is G.",
      expectedNote: "G",
      expectedLocations: [],
      matchedLocations: [],
      missedLocations: [],
      incorrectLocations: [],
      totalAnswered: 1,
      correctCount: 1,
    });

    render(<FretboardTrainerView />);
    await user.click(screen.getByRole("button", { name: /start exercise/i }));
    expect(await screen.findByText("What note is at String 3, Fret 0?")).toBeInTheDocument();

    await user.click(screen.getByRole("button", { name: "G" }));
    await user.click(screen.getByRole("button", { name: /submit answer/i }));
    expect(await screen.findByText(/Correct — that location is G\./i)).toBeInTheDocument();

    await user.click(screen.getByRole("button", { name: /finish session/i }));
    expect(await screen.findByText(/Session Complete/i)).toBeInTheDocument();
    expect(screen.getByText("100%")).toBeInTheDocument();

    await user.click(screen.getByRole("button", { name: /repeat session/i }));
    expect(mockStartFretboardExercise).toHaveBeenCalledTimes(2);
  });

  it("supports interactive grid find_note selection and Abandon", async () => {
    const user = userEvent.setup();
    mockStartFretboardExercise.mockResolvedValue({
      sessionId: "ft-1",
      module: "fretboard_trainer",
      category: "find_note",
      difficulty: "beginner",
      strictSpelling: false,
      scaleId: "",
      scaleName: "",
      rootKey: "",
      teachingSystemId: "",
      positionIndex: 0,
      totalQuestions: 1,
      tuningId: "standard_6",
      tuningName: "Standard (E)",
      strings: stdStrings,
      fretCount: 22,
      inlayFrets: [3, 5, 7, 9, 12],
      stringRange: { min: 1, max: 4 },
      fretRange: { min: 0, max: 5 },
      positionLocations: [],
      questions: [
        {
          index: 0,
          category: "find_note",
          promptText: "Find every occurrence of G in the highlighted range.",
          targetLocation: null,
          targetPitchLabel: "G",
          targetDegreeLabel: "",
          stringRange: { min: 1, max: 4 },
          fretRange: { min: 0, max: 5 },
        },
      ],
    });

    render(<FretboardTrainerView />);
    await user.click(screen.getByRole("radio", { name: "Find the Note" }));
    await user.click(screen.getByRole("button", { name: /start exercise/i }));

    const openG = await screen.findByRole("button", { name: "String 3, Fret 0" });
    await user.click(openG);
    expect(screen.getByText(/1 selected/i)).toBeInTheDocument();

    await user.click(screen.getByRole("button", { name: /abandon/i }));
    expect(mockAbandonSession).toHaveBeenCalledWith("ft-1");
    expect(await screen.findByRole("button", { name: /start exercise/i })).toBeInTheDocument();
  });
});
