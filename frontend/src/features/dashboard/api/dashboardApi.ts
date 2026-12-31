import {
  type CategoryAccuracyDTO,
  type DashboardRecentScaleDTO,
  DashboardService,
  type QuickResumeTargetDTO,
  type SessionSummaryDTO,
} from "@bindings/fretless/internal/delivery/wails";

export interface DashboardSummaryView {
  totalPracticeDurationSec: number;
  totalCompletedSessions: number;
  totalQuestionsAnswered: number;
  totalCorrectAnswers: number;
  overallAccuracy: number;
  categoryAccuracies: CategoryAccuracyDTO[];
  recentScales: DashboardRecentScaleDTO[];
  recentSessions: SessionSummaryDTO[];
  quickResumeTarget: QuickResumeTargetDTO | null;
}

export type {
  CategoryAccuracyDTO,
  DashboardRecentScaleDTO,
  QuickResumeTargetDTO,
  SessionSummaryDTO,
};

export async function fetchDashboardSummary(): Promise<DashboardSummaryView> {
  const dto = await DashboardService.GetSummary();
  return {
    totalPracticeDurationSec: dto.totalPracticeDurationSec,
    totalCompletedSessions: dto.totalCompletedSessions,
    totalQuestionsAnswered: dto.totalQuestionsAnswered,
    totalCorrectAnswers: dto.totalCorrectAnswers,
    overallAccuracy: dto.overallAccuracy,
    categoryAccuracies: dto.categoryAccuracies ?? [],
    recentScales: dto.recentScales ?? [],
    recentSessions: dto.recentSessions ?? [],
    quickResumeTarget: dto.quickResumeTarget ?? null,
  };
}
