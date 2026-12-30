import {
  type ExerciseQuestionDTO,
  type FretLocationDTO,
  PracticeService,
  type RootKeyDTO,
  ScaleService,
  type ScaleSummaryDTO,
  type SessionSummaryDTO,
  type StringSpecDTO,
} from "@bindings/fretless/internal/delivery/wails";
import type {
  FretLocationView,
  FretRangeView,
  StringRangeView,
} from "@shared/fretboard";

export type ExerciseCategory =
  | "note_id"
  | "find_note"
  | "scale_id"
  | "degree_id";

export type DifficultyLevel = "beginner" | "intermediate" | "advanced";

export interface FretboardExerciseConfig {
  category: ExerciseCategory;
  difficulty: DifficultyLevel;
  scaleId: string;
  rootKey: string;
  stringRange: StringRangeView;
  fretRange: FretRangeView;
  strictSpelling: boolean;
  questionCount: number;
}

export interface ActiveSessionView {
  sessionId: string;
  module: string;
  category: string;
  difficulty: string;
  strictSpelling: boolean;
  scaleId: string;
  scaleName: string;
  rootKey: string;
  teachingSystemId: string;
  positionIndex: number;
  totalQuestions: number;
  tuningId: string;
  tuningName: string;
  strings: StringSpecDTO[];
  fretCount: number;
  inlayFrets: number[];
  stringRange: StringRangeView;
  fretRange: FretRangeView;
  positionLocations: FretLocationDTO[];
  questions: ExerciseQuestionDTO[];
}

export interface AnswerFeedbackView {
  questionIndex: number;
  isCorrect: boolean;
  explanation: string;
  expectedNote: string;
  expectedLocations: FretLocationDTO[];
  matchedLocations: FretLocationDTO[];
  missedLocations: FretLocationDTO[];
  incorrectLocations: FretLocationDTO[];
  totalAnswered: number;
  correctCount: number;
}

export type {
  RootKeyDTO,
  ScaleSummaryDTO,
  SessionSummaryDTO,
};

export async function fetchTrainerCatalog(): Promise<{
  scales: ScaleSummaryDTO[];
  rootKeys: RootKeyDTO[];
}> {
  const [scales, rootKeys] = await Promise.all([
    ScaleService.ListScales(),
    ScaleService.ListRootKeys(),
  ]);
  return {
    scales: scales ?? [],
    rootKeys: rootKeys ?? [],
  };
}

export async function startFretboardSession(
  cfg: FretboardExerciseConfig
): Promise<ActiveSessionView> {
  const needsScale =
    cfg.category === "scale_id" || cfg.category === "degree_id";
  const dto = await PracticeService.StartFretboardExercise({
    category: cfg.category,
    difficulty: cfg.difficulty,
    scaleId: needsScale ? cfg.scaleId : "",
    rootKey: needsScale ? cfg.rootKey : "",
    stringRange: cfg.stringRange,
    fretRange: cfg.fretRange,
    strictSpelling: cfg.strictSpelling,
    questionCount: cfg.questionCount,
  });
  return {
    ...dto,
    strings: dto.strings ?? [],
    inlayFrets: dto.inlayFrets ?? [],
    positionLocations: dto.positionLocations ?? [],
    questions: dto.questions ?? [],
  };
}

export async function submitFretboardAnswer(params: {
  sessionId: string;
  questionIndex: number;
  spelledNote: string;
  locations: FretLocationView[];
  responseTimeMs: number;
}): Promise<AnswerFeedbackView> {
  const dto = await PracticeService.SubmitExerciseAnswer(params);
  return {
    ...dto,
    expectedLocations: dto.expectedLocations ?? [],
    matchedLocations: dto.matchedLocations ?? [],
    missedLocations: dto.missedLocations ?? [],
    incorrectLocations: dto.incorrectLocations ?? [],
  };
}

export async function completeFretboardSession(
  sessionId: string
): Promise<SessionSummaryDTO> {
  return PracticeService.CompleteSession(sessionId);
}

export async function abandonFretboardSession(
  sessionId: string
): Promise<SessionSummaryDTO> {
  return PracticeService.AbandonSession(sessionId);
}
