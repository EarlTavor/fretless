import {
  type ExerciseQuestionDTO,
  type FretLocationDTO,
  PracticeService,
  type RootKeyDTO,
  ScaleService,
  type ScaleSummaryDTO,
  type SessionSummaryDTO,
  type StringSpecDTO,
  type TeachingSystemDTO,
} from "@bindings/fretless/internal/delivery/wails";
import type {
  FretLocationView,
  FretRangeView,
  FretboardConnectionRole,
  FretboardLabelMode,
  FretboardNoteState,
  FretboardNoteView,
  FretboardPositionView,
  FretboardStringView,
  FretboardViewMode,
} from "@shared/fretboard";

export type PatternTrainerMode =
  | "learning"
  | "memorization"
  | "position_connection";

export type MemorizationStage = 1 | 2 | 3 | 4 | 5;

export interface MappedPatternProjection {
  scaleId: string;
  scaleName: string;
  rootKey: string;
  tuningId: string;
  tuningName: string;
  strings: FretboardStringView[];
  fretCount: number;
  inlayFrets: number[];
  teachingSystemId: string;
  viewMode: FretboardViewMode;
  labelMode: FretboardLabelMode;
  activePosition: number;
  positionsAvailable: boolean;
  positionsUnavailableReason: string;
  viewportFocusRange: FretRangeView;
  positions: FretboardPositionView[];
  notes: FretboardNoteView[];
}

export interface PatternViewModel {
  positionsAvailable: boolean;
  positionsUnavailableReason: string;
  stage: MemorizationStage;
  suppressAnswerHints: boolean;
  projection: MappedPatternProjection;
}

export interface PositionConnectionModel {
  positionsAvailable: boolean;
  positionsUnavailableReason: string;
  primaryIndex: number;
  adjacentIndex: number;
  primaryLabel: string;
  adjacentLabel: string;
  sharedLocations: FretLocationView[];
  primaryOnlyLocations: FretLocationView[];
  adjacentOnlyLocations: FretLocationView[];
  projection: MappedPatternProjection;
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
  stringRange: { min: number; max: number };
  fretRange: { min: number; max: number };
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
  TeachingSystemDTO,
};

function locKey(loc: FretLocationView): string {
  return `${loc.stringNumber}:${loc.fret}`;
}

function normalizeLabelMode(raw: string): FretboardLabelMode {
  return raw === "degree" || raw === "hidden" ? raw : "note";
}

function normalizeViewMode(raw: string): FretboardViewMode {
  return raw === "position" ? "position" : "full";
}

function normalizeNoteState(raw: string): FretboardNoteState {
  switch (raw) {
    case "root":
    case "scale":
    case "selected":
    case "detected":
    case "muted":
      return raw;
    default:
      return "scale";
  }
}

function mapProjection(
  dto: Awaited<ReturnType<typeof PracticeService.GetPatternView>>["projection"],
  roleByKey?: ReadonlyMap<string, FretboardConnectionRole>
): MappedPatternProjection {
  return {
    scaleId: dto.scaleId,
    scaleName: dto.scaleName,
    rootKey: dto.rootKey,
    tuningId: dto.tuningId,
    tuningName: dto.tuningName,
    strings: (dto.strings ?? []).map((s) => ({
      number: s.number,
      label: s.label,
    })),
    fretCount: dto.fretCount,
    inlayFrets: dto.inlayFrets ?? [],
    teachingSystemId: dto.teachingSystemId,
    viewMode: normalizeViewMode(dto.viewMode),
    labelMode: normalizeLabelMode(dto.labelMode),
    activePosition: dto.activePosition,
    positionsAvailable: dto.positionsAvailable,
    positionsUnavailableReason: dto.positionsUnavailableReason,
    viewportFocusRange: {
      min: dto.viewportFocusRange.min,
      max: dto.viewportFocusRange.max,
    },
    positions: (dto.positions ?? []).map((p) => ({
      index: p.index,
      label: p.label,
      fretRange: { min: p.fretRange.min, max: p.fretRange.max },
      octaveVariants: (p.octaveVariants ?? []).map((v) => ({
        min: v.min,
        max: v.max,
      })),
      locations: (p.locations ?? []).map((l) => ({
        stringNumber: l.stringNumber,
        fret: l.fret,
      })),
    })),
    notes: (dto.notes ?? []).map((n) => ({
      stringNumber: n.stringNumber,
      fret: n.fret,
      midi: n.midi,
      noteName: n.noteName,
      octave: n.octave,
      frequencyHz: n.frequencyHz,
      degree: n.degree,
      isRoot: n.isRoot,
      state: normalizeNoteState(n.state),
      positionId: n.positionId,
      connectionRole: roleByKey?.get(locKey(n)),
    })),
  };
}

export async function fetchPatternCatalog(): Promise<{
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

export async function fetchTeachingSystems(
  scaleId: string
): Promise<TeachingSystemDTO[]> {
  return (await ScaleService.ListTeachingSystems(scaleId)) ?? [];
}

export async function fetchPatternView(params: {
  scaleId: string;
  rootKey: string;
  teachingSystemId: string;
  positionIndex: number;
  stage: MemorizationStage;
}): Promise<PatternViewModel> {
  const dto = await PracticeService.GetPatternView(params);
  const stage: MemorizationStage =
    dto.stage >= 1 && dto.stage <= 5
      ? (dto.stage as MemorizationStage)
      : params.stage;
  return {
    positionsAvailable: dto.positionsAvailable,
    positionsUnavailableReason: dto.positionsUnavailableReason,
    stage,
    suppressAnswerHints: dto.suppressAnswerHints,
    projection: mapProjection(dto.projection),
  };
}

export async function fetchPositionConnection(params: {
  scaleId: string;
  rootKey: string;
  teachingSystemId: string;
  primaryIndex: number;
  adjacentIndex: number;
}): Promise<PositionConnectionModel> {
  const dto = await PracticeService.GetPositionConnection(params);
  const shared = dto.sharedLocations ?? [];
  const primaryOnly = dto.primaryOnlyLocations ?? [];
  const adjacentOnly = dto.adjacentOnlyLocations ?? [];

  const roleByKey = new Map<string, FretboardConnectionRole>();
  for (const loc of primaryOnly) roleByKey.set(locKey(loc), "primary");
  for (const loc of adjacentOnly) roleByKey.set(locKey(loc), "adjacent");
  for (const loc of shared) roleByKey.set(locKey(loc), "shared");

  return {
    positionsAvailable: dto.positionsAvailable,
    positionsUnavailableReason: dto.positionsUnavailableReason,
    primaryIndex: dto.primaryIndex,
    adjacentIndex: dto.adjacentIndex,
    primaryLabel: dto.primaryLabel,
    adjacentLabel: dto.adjacentLabel,
    sharedLocations: shared,
    primaryOnlyLocations: primaryOnly,
    adjacentOnlyLocations: adjacentOnly,
    projection: mapProjection(dto.projection, roleByKey),
  };
}

export async function startPatternRecallSession(params: {
  scaleId: string;
  rootKey: string;
  teachingSystemId: string;
  positionIndex: number;
  questionCount: number;
}): Promise<ActiveSessionView> {
  const dto = await PracticeService.StartPatternSession(params);
  return {
    ...dto,
    strings: dto.strings ?? [],
    inlayFrets: dto.inlayFrets ?? [],
    positionLocations: dto.positionLocations ?? [],
    questions: dto.questions ?? [],
  };
}

export async function submitRecallAnswer(params: {
  sessionId: string;
  questionIndex: number;
  spelledNote: string;
  responseTimeMs: number;
}): Promise<AnswerFeedbackView> {
  const dto = await PracticeService.SubmitExerciseAnswer({
    ...params,
    locations: [],
  });
  return {
    ...dto,
    expectedLocations: dto.expectedLocations ?? [],
    matchedLocations: dto.matchedLocations ?? [],
    missedLocations: dto.missedLocations ?? [],
    incorrectLocations: dto.incorrectLocations ?? [],
  };
}

export async function completeRecallSession(
  sessionId: string
): Promise<SessionSummaryDTO> {
  return PracticeService.CompleteSession(sessionId);
}

export async function abandonRecallSession(
  sessionId: string
): Promise<SessionSummaryDTO> {
  return PracticeService.AbandonSession(sessionId);
}
