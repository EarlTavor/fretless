package wails

import (
	"fmt"
	"fretless/internal/domain/practice"

	dashboardapp "fretless/internal/application/dashboard"
)

// DashboardRecentScaleDTO represents one recently studied scale entry.
type DashboardRecentScaleDTO struct {
	ScaleID            string `json:"scaleId"`
	ScaleName          string `json:"scaleName"`
	RootKey            string `json:"rootKey"`
	TeachingSystemID   string `json:"teachingSystemId"`
	TeachingSystemName string `json:"teachingSystemName"`
	LastStudiedAt      string `json:"lastStudiedAt"`
}

// CategoryAccuracyDTO represents aggregate accuracy for one exercise category.
type CategoryAccuracyDTO struct {
	Category     string  `json:"category"`
	Label        string  `json:"label"`
	TotalCount   int     `json:"totalCount"`
	CorrectCount int     `json:"correctCount"`
	Accuracy     float64 `json:"accuracy"`
}

// QuickResumeTargetDTO describes the single most recent study or practice activity.
type QuickResumeTargetDTO struct {
	Kind             string `json:"kind"`
	Label            string `json:"label"`
	Subtitle         string `json:"subtitle"`
	Timestamp        string `json:"timestamp"`
	ScaleID          string `json:"scaleId"`
	RootKey          string `json:"rootKey"`
	TeachingSystemID string `json:"teachingSystemId"`
	Module           string `json:"module"`
	Category         string `json:"category"`
	Difficulty       string `json:"difficulty"`
	PositionIndex    int    `json:"positionIndex"`
}

// DashboardSummaryDTO carries the minimal Dashboard overview payload.
type DashboardSummaryDTO struct {
	TotalPracticeDurationSec int                       `json:"totalPracticeDurationSec"`
	TotalCompletedSessions   int                       `json:"totalCompletedSessions"`
	TotalQuestionsAnswered   int                       `json:"totalQuestionsAnswered"`
	TotalCorrectAnswers      int                       `json:"totalCorrectAnswers"`
	OverallAccuracy          float64                   `json:"overallAccuracy"`
	CategoryAccuracies       []CategoryAccuracyDTO     `json:"categoryAccuracies"`
	RecentScales             []DashboardRecentScaleDTO `json:"recentScales"`
	RecentSessions           []SessionSummaryDTO       `json:"recentSessions"`
	QuickResumeTarget        *QuickResumeTargetDTO     `json:"quickResumeTarget"`
}

func categoryLabel(cat practice.ExerciseCategory) string {
	switch cat {
	case practice.CategoryNoteID:
		return "Note ID"
	case practice.CategoryFindNote:
		return "Find the Note"
	case practice.CategoryScaleID:
		return "Scale ID"
	case practice.CategoryDegreeID:
		return "Scale Degree ID"
	default:
		return string(cat)
	}
}

func moduleLabel(mod practice.PracticeModule) string {
	switch mod {
	case practice.ModulePatternTrainer:
		return "Pattern Trainer"
	case practice.ModuleFretboardTrainer:
		return "Fretboard Trainer"
	default:
		return string(mod)
	}
}

func toDashboardSummaryDTO(out dashboardapp.SummaryOutput) DashboardSummaryDTO {
	s := out.Summary

	catDTOs := make([]CategoryAccuracyDTO, len(s.CategoryAccuracies))
	for i, ca := range s.CategoryAccuracies {
		catDTOs[i] = CategoryAccuracyDTO{
			Category:     string(ca.Category),
			Label:        categoryLabel(ca.Category),
			TotalCount:   ca.TotalCount,
			CorrectCount: ca.CorrectCount,
			Accuracy:     ca.Accuracy,
		}
	}

	recentScales := make([]DashboardRecentScaleDTO, len(s.RecentScales))
	for i, rec := range s.RecentScales {
		scaleName := out.ScaleNames[rec.ScaleID]
		if scaleName == "" {
			scaleName = rec.ScaleID
		}
		systemName := out.SystemNames[rec.TeachingSystemID]
		recentScales[i] = DashboardRecentScaleDTO{
			ScaleID:            rec.ScaleID,
			ScaleName:          scaleName,
			RootKey:            rec.RootKey,
			TeachingSystemID:   rec.TeachingSystemID,
			TeachingSystemName: systemName,
			LastStudiedAt:      rec.LastStudiedAt.UTC().Format("2006-01-02T15:04:05.000Z"),
		}
	}

	recentSessions := make([]SessionSummaryDTO, len(s.RecentSessions))
	for i, sess := range s.RecentSessions {
		scaleName := out.ScaleNames[sess.ScaleID]
		if scaleName == "" {
			scaleName = sess.ScaleID
		}
		recentSessions[i] = toSessionSummaryDTO(sess, scaleName)
	}

	var quickResume *QuickResumeTargetDTO
	if s.QuickResumeTarget != nil {
		q := s.QuickResumeTarget
		label, subtitle := buildQuickResumeLabels(q, out.ScaleNames, out.SystemNames)
		quickResume = &QuickResumeTargetDTO{
			Kind:             string(q.Kind),
			Label:            label,
			Subtitle:         subtitle,
			Timestamp:        q.Timestamp.UTC().Format("2006-01-02T15:04:05.000Z"),
			ScaleID:          q.ScaleID,
			RootKey:          q.RootKey,
			TeachingSystemID: q.TeachingSystemID,
			Module:           string(q.Module),
			Category:         string(q.Category),
			Difficulty:       string(q.Difficulty),
			PositionIndex:    q.PositionIndex,
		}
	}

	return DashboardSummaryDTO{
		TotalPracticeDurationSec: s.TotalPracticeDurationSec,
		TotalCompletedSessions:   s.TotalCompletedSessions,
		TotalQuestionsAnswered:   s.TotalQuestionsAnswered,
		TotalCorrectAnswers:      s.TotalCorrectAnswers,
		OverallAccuracy:          s.OverallAccuracy,
		CategoryAccuracies:       catDTOs,
		RecentScales:             recentScales,
		RecentSessions:           recentSessions,
		QuickResumeTarget:        quickResume,
	}
}

func buildQuickResumeLabels(q *practice.QuickResumeTarget, scaleNames, systemNames map[string]string) (label, subtitle string) {
	if q.Kind == practice.QuickResumeScale {
		scaleName := scaleNames[q.ScaleID]
		if scaleName == "" {
			scaleName = q.ScaleID
		}
		label = fmt.Sprintf("%s %s", q.RootKey, scaleName)
		subtitle = systemNames[q.TeachingSystemID]
		if subtitle == "" {
			subtitle = "Full Fretboard"
		}
		return label, subtitle
	}

	label = categoryLabel(q.Category)
	subtitle = moduleLabel(q.Module)
	if q.ScaleID != "" {
		scaleName := scaleNames[q.ScaleID]
		if scaleName == "" {
			scaleName = q.ScaleID
		}
		subtitle = fmt.Sprintf("%s · %s %s", subtitle, q.RootKey, scaleName)
	}
	return label, subtitle
}
