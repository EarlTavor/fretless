package practice

import "slices"

// ComputeDashboardSummary builds the Dashboard read model from completed practice stats and recent lists.
func ComputeDashboardSummary(
	recentScales []StudyRecord,
	completedSessions []PracticeSession,
	stats CompletedStats,
	maxItems int,
) DashboardSummary {
	if maxItems <= 0 {
		maxItems = DefaultDashboardMaxItems
	}

	cappedScales := slices.Clone(recentScales)
	if len(cappedScales) > maxItems {
		cappedScales = cappedScales[:maxItems]
	}
	cappedSessions := slices.Clone(completedSessions)
	if len(cappedSessions) > maxItems {
		cappedSessions = cappedSessions[:maxItems]
	}

	categories := AllExerciseCategories()
	categoryAccuracies := make([]CategoryAccuracy, len(categories))
	for i, cat := range categories {
		tally := stats.ByCategory[cat]
		categoryAccuracies[i] = CategoryAccuracy{
			Category:     cat,
			TotalCount:   tally.TotalCount,
			CorrectCount: tally.CorrectCount,
			Accuracy:     safeAccuracy(tally.CorrectCount, tally.TotalCount),
		}
	}

	totalSessions := max(0, stats.TotalSessions)
	if totalSessions == 0 && len(completedSessions) > 0 {
		totalSessions = len(completedSessions)
	}

	return DashboardSummary{
		TotalPracticeDurationSec: max(0, stats.TotalDurationSec),
		TotalCompletedSessions:   totalSessions,
		TotalQuestionsAnswered:   max(0, stats.TotalQuestions),
		TotalCorrectAnswers:      max(0, stats.TotalCorrect),
		OverallAccuracy:          safeAccuracy(stats.TotalCorrect, stats.TotalQuestions),
		CategoryAccuracies:       categoryAccuracies,
		RecentScales:             cappedScales,
		RecentSessions:           cappedSessions,
		QuickResumeTarget:        pickQuickResume(cappedScales, cappedSessions),
	}
}

func safeAccuracy(correct, total int) float64 {
	if total <= 0 {
		return 0
	}
	return float64(correct) / float64(total)
}

func pickQuickResume(recentScales []StudyRecord, recentSessions []PracticeSession) *QuickResumeTarget {
	hasScale := len(recentScales) > 0
	hasSession := len(recentSessions) > 0 && recentSessions[0].EndedAt != nil

	if !hasScale && !hasSession {
		return nil
	}

	if hasSession && !hasScale {
		return sessionQuickResume(recentSessions[0])
	}
	if hasScale && !hasSession {
		return scaleQuickResume(recentScales[0])
	}

	scaleTS := recentScales[0].LastStudiedAt
	sessionTS := *recentSessions[0].EndedAt
	if scaleTS.After(sessionTS) {
		return scaleQuickResume(recentScales[0])
	}

	return sessionQuickResume(recentSessions[0])
}

func scaleQuickResume(rec StudyRecord) *QuickResumeTarget {
	return &QuickResumeTarget{
		Kind:             QuickResumeScale,
		Timestamp:        rec.LastStudiedAt,
		ScaleID:          rec.ScaleID,
		RootKey:          rec.RootKey,
		TeachingSystemID: rec.TeachingSystemID,
	}
}

func sessionQuickResume(sess PracticeSession) *QuickResumeTarget {
	ts := sess.StartedAt
	if sess.EndedAt != nil {
		ts = *sess.EndedAt
	}
	return &QuickResumeTarget{
		Kind:             QuickResumeSession,
		Timestamp:        ts,
		ScaleID:          sess.ScaleID,
		RootKey:          sess.RootKey,
		TeachingSystemID: sess.TeachingSystemID,
		Module:           sess.Module,
		Category:         sess.Category,
		Difficulty:       sess.Difficulty,
		PositionIndex:    sess.PositionIndex,
	}
}
