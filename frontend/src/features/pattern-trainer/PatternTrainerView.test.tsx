import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { beforeEach, describe, expect, it, vi } from "vitest";
import { useNavigationStore } from "@stores/useNavigationStore";
import { useSettingsStore } from "@stores/useSettingsStore";
import { PatternTrainerView } from "./components/PatternTrainerView";

const mockListScales = vi.fn();
const mockListRootKeys = vi.fn();
const mockListTeachingSystems = vi.fn();
const mockGetPatternView = vi.fn();
const mockGetPositionConnection = vi.fn();
const mockStartPatternSession = vi.fn();
const mockSubmitExerciseAnswer = vi.fn();
const mockCompleteSession = vi.fn();
const mockAbandonSession = vi.fn();

vi.mock("@bindings/fretless/internal/delivery/wails", () => ({
  ScaleService: {
    ListScales: () => mockListScales(),
    ListRootKeys: () => mockListRootKeys(),
    ListTeachingSystems: (id: string) => mockListTeachingSystems(id),
  },
  PracticeService: {
    GetPatternView: (req: unknown) => mockGetPatternView(req),
    GetPositionConnection: (req: unknown) => mockGetPositionConnection(req),
    StartPatternSession: (req: unknown) => mockStartPatternSession(req),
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

const pos1Notes = [
  { stringNumber: 6, fret: 5, midi: 45, noteName: "A", octave: 2, frequencyHz: 110, degree: "1", isRoot: true, state: "root", positionId: 1 },
  { stringNumber: 6, fret: 8, midi: 48, noteName: "C", octave: 3, frequencyHz: 130.8, degree: "b3", isRoot: false, state: "scale", positionId: 1 },
];

const samplePositions = [
  { index: 1, label: "Position 1", fretRange: { min: 5, max: 8 }, octaveVariants: [], locations: [{ stringNumber: 6, fret: 5 }, { stringNumber: 6, fret: 8 }] },
  { index: 2, label: "Position 2", fretRange: { min: 7, max: 10 }, octaveVariants: [], locations: [{ stringNumber: 6, fret: 8 }] },
];

function makeProjection(overrides: Record<string, unknown> = {}) {
  return {
    scaleId: "minor_pentatonic",
    scaleName: "Minor Pentatonic",
    scaleCategory: "pentatonic",
    scaleFormula: "1 - b3 - 4 - 5 - b7",
    scaleStepPattern: "m3 - W - W - m3 - W",
    scaleDescription: "Five-note minor scale.",
    rootKey: "A",
    scaleNotes: [],
    tuningId: "standard_6",
    tuningName: "Standard (E)",
    strings: stdStrings,
    fretCount: 22,
    inlayFrets: [3, 5, 7, 9, 12],
    preferredAccidental: "auto",
    referenceA4Hz: 440,
    teachingSystemId: "pentatonic_5pos",
    viewMode: "position",
    labelMode: "note",
    activePosition: 1,
    positionsAvailable: true,
    positionsUnavailableReason: "",
    viewportFocusRange: { min: 4, max: 9 },
    positions: samplePositions,
    notes: pos1Notes,
    ...overrides,
  };
}

describe("PatternTrainerView", () => {
  beforeEach(() => {
    mockListScales.mockReset();
    mockListRootKeys.mockReset();
    mockListTeachingSystems.mockReset();
    mockGetPatternView.mockReset();
    mockGetPositionConnection.mockReset();
    mockStartPatternSession.mockReset();
    mockSubmitExerciseAnswer.mockReset();
    mockCompleteSession.mockReset();
    mockAbandonSession.mockReset();

    mockListScales.mockResolvedValue([
      { id: "minor_pentatonic", name: "Minor Pentatonic", category: "pentatonic", formula: "1 - b3 - 4 - 5 - b7", stepPattern: "", description: "", noteCount: 5 },
    ]);
    mockListRootKeys.mockResolvedValue([{ value: "A", label: "A", pitchClass: 9 }]);
    mockListTeachingSystems.mockResolvedValue([
      { id: "pentatonic_5pos", name: "5-Position Pentatonic", description: "", compatibleWithActiveTuning: true, incompatibilityReason: "" },
    ]);
    mockGetPatternView.mockImplementation((req: { stage: number }) =>
      Promise.resolve({
        positionsAvailable: true,
        positionsUnavailableReason: "",
        stage: req.stage,
        suppressAnswerHints: req.stage === 3 || req.stage === 4,
        projection: makeProjection({
          labelMode: req.stage === 2 ? "degree" : req.stage >= 3 ? "hidden" : "note",
          notes: req.stage === 4 ? [pos1Notes[0]] : pos1Notes,
        }),
      })
    );
    mockGetPositionConnection.mockResolvedValue({
      positionsAvailable: true,
      positionsUnavailableReason: "",
      primaryIndex: 1,
      adjacentIndex: 2,
      primaryLabel: "Position 1",
      adjacentLabel: "Position 2",
      sharedLocations: [{ stringNumber: 6, fret: 8 }],
      primaryOnlyLocations: [{ stringNumber: 6, fret: 5 }],
      adjacentOnlyLocations: [{ stringNumber: 6, fret: 10 }],
      projection: makeProjection({
        notes: [
          pos1Notes[0],
          pos1Notes[1],
          { stringNumber: 6, fret: 10, midi: 50, noteName: "D", octave: 3, frequencyHz: 146.8, degree: "4", isRoot: false, state: "scale", positionId: 2 },
        ],
      }),
    });
    mockStartPatternSession.mockResolvedValue({
      sessionId: "pat-1",
      module: "pattern_trainer",
      category: "note_id",
      difficulty: "beginner",
      strictSpelling: false,
      scaleId: "minor_pentatonic",
      scaleName: "Minor Pentatonic",
      rootKey: "A",
      teachingSystemId: "pentatonic_5pos",
      positionIndex: 1,
      totalQuestions: 1,
      tuningId: "standard_6",
      tuningName: "Standard (E)",
      strings: stdStrings,
      fretCount: 22,
      inlayFrets: [3, 5, 7, 9, 12],
      stringRange: { min: 1, max: 6 },
      fretRange: { min: 5, max: 8 },
      positionLocations: [{ stringNumber: 6, fret: 5 }, { stringNumber: 6, fret: 8 }],
      questions: [
        {
          index: 0,
          category: "note_id",
          promptText: "What note is at String 6, Fret 5?",
          targetLocation: { stringNumber: 6, fret: 5 },
          targetPitchLabel: "",
          targetDegreeLabel: "",
          stringRange: { min: 1, max: 6 },
          fretRange: { min: 5, max: 8 },
        },
      ],
    });
    mockSubmitExerciseAnswer.mockResolvedValue({
      questionIndex: 0,
      isCorrect: true,
      explanation: "Correct — that location is A.",
      expectedNote: "A",
      expectedLocations: [],
      matchedLocations: [],
      missedLocations: [],
      incorrectLocations: [],
      totalAnswered: 1,
      correctCount: 1,
    });
    mockCompleteSession.mockResolvedValue({
      id: "pat-1",
      module: "pattern_trainer",
      category: "note_id",
      scaleId: "minor_pentatonic",
      scaleName: "Minor Pentatonic",
      rootKey: "A",
      teachingSystemId: "pentatonic_5pos",
      positionIndex: 1,
      difficulty: "beginner",
      status: "completed",
      startedAt: "2026-12-30T10:00:00.000Z",
      endedAt: "2026-12-30T10:00:15.000Z",
      durationSec: 15,
      totalQuestions: 1,
      correctCount: 1,
      accuracy: 1,
    });

    useNavigationStore.setState({
      activeModule: "pattern-trainer",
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

  it("supports switching Memorization Stages 1-5 including Stage 5 recall drill", async () => {
    const user = userEvent.setup();
    render(<PatternTrainerView />);

    expect(await screen.findByText("Learning")).toBeInTheDocument();
    await user.click(screen.getByRole("radio", { name: "Memorization" }));
    await user.click(await screen.findByRole("radio", { name: /4 Roots Only/i }));
    expect(mockGetPatternView).toHaveBeenCalledWith(expect.objectContaining({ stage: 4 }));

    await user.click(screen.getByRole("radio", { name: /5 Recall Drill/i }));
    await user.click(await screen.findByRole("button", { name: /start recall drill/i }));

    expect(await screen.findByText("What note is at String 6, Fret 5?")).toBeInTheDocument();
    await user.click(screen.getByRole("button", { name: "A" }));
    await user.click(screen.getByRole("button", { name: /submit answer/i }));
    expect(await screen.findByText(/Correct — that location is A\./i)).toBeInTheDocument();
  });

  it("renders Position Connection legend and navigates to Full Fretboard", async () => {
    const user = userEvent.setup();
    render(<PatternTrainerView />);

    await user.click(await screen.findByRole("radio", { name: "Position Connection" }));
    expect(await screen.findByText(/Shared Overlap/i)).toBeInTheDocument();

    await user.click(screen.getByRole("button", { name: /open in full fretboard/i }));
    const nav = useNavigationStore.getState();
    expect(nav.activeModule).toBe("scale-explorer");
    expect(nav.resumePayload).toEqual({
      kind: "scale",
      scaleId: "minor_pentatonic",
      rootKey: "A",
      teachingSystemId: "pentatonic_5pos",
      viewMode: "full",
      positionIndex: 1,
    });
  });

  it("shows incompatibility notice on alternate tunings with Open in Scale Explorer action", async () => {
    const user = userEvent.setup();
    mockGetPatternView.mockResolvedValue({
      positionsAvailable: false,
      positionsUnavailableReason: "No position system supports Minor Pentatonic in Drop D tuning.",
      stage: 1,
      suppressAnswerHints: false,
      projection: makeProjection({ tuningId: "drop_d", tuningName: "Drop D", positionsAvailable: false, positions: [] }),
    });

    render(<PatternTrainerView />);
    expect(await screen.findByText(/No position system supports Minor Pentatonic in Drop D tuning\./i)).toBeInTheDocument();
    await user.click(screen.getByRole("button", { name: /open in scale explorer/i }));
    expect(useNavigationStore.getState().activeModule).toBe("scale-explorer");
  });

  it("uses system-consistent position label in Stage 5 recall drill header for CAGED", async () => {
    const user = userEvent.setup();
    const cagedPositions = [
      { index: 1, label: "C Shape", fretRange: { min: 0, max: 3 }, octaveVariants: [], locations: [] },
      { index: 2, label: "A Shape", fretRange: { min: 2, max: 6 }, octaveVariants: [], locations: [] },
    ];
    mockListTeachingSystems.mockResolvedValue([
      { id: "caged", name: "CAGED System", description: "", compatibleWithActiveTuning: true, incompatibilityReason: "" },
    ]);
    mockGetPatternView.mockImplementation((req: { stage: number; positionIndex: number }) =>
      Promise.resolve({
        positionsAvailable: true,
        positionsUnavailableReason: "",
        stage: req.stage,
        suppressAnswerHints: req.stage === 3 || req.stage === 4,
        projection: makeProjection({
          teachingSystemId: "caged",
          activePosition: req.positionIndex,
          positions: cagedPositions,
        }),
      })
    );

    render(<PatternTrainerView />);
    await user.click(await screen.findByRole("radio", { name: "Memorization" }));
    await user.click(await screen.findByRole("button", { name: /A Shape/i }));
    await user.click(screen.getByRole("radio", { name: /5 Recall Drill/i }));

    expect(await screen.findByText("Stage 5 — A Shape Recall Drill")).toBeInTheDocument();
  });

  it("does not expose placeholder octave 0 in Stage 5 aria-labels or tooltips after feedback", async () => {
    const user = userEvent.setup();
    render(<PatternTrainerView />);

    await user.click(await screen.findByRole("radio", { name: "Memorization" }));
    await user.click(await screen.findByRole("radio", { name: /5 Recall Drill/i }));
    await user.click(await screen.findByRole("button", { name: /start recall drill/i }));

    await screen.findByText("What note is at String 6, Fret 5?");
    await user.click(screen.getByRole("button", { name: "A" }));
    await user.click(screen.getByRole("button", { name: /submit answer/i }));
    await screen.findByText(/Correct — that location is A\./i);

    const targetNote = screen.getByTestId("note-6-5");
    const mutedNote = screen.getByTestId("note-6-8");
    expect(targetNote.getAttribute("aria-label")).not.toContain("A0");
    expect(targetNote).toHaveAttribute("aria-label", "String 6, Fret 5");
    expect(mutedNote.getAttribute("aria-label")).not.toMatch(/^0/);
    expect(mutedNote).toHaveAttribute("aria-label", "String 6, Fret 8");

    await user.hover(targetNote);
    expect(screen.queryByRole("tooltip")).toBeNull();
  });
});
