package wails

import (
	"fretless/internal/domain/music"
	"fretless/internal/domain/practice"
	"slices"

	practiceapp "fretless/internal/application/practice"
	scaleapp "fretless/internal/application/scale"
)

// StringRangeDTO represents an inclusive 1-based string span [min, max].
type StringRangeDTO struct {
	Min int `json:"min"`
	Max int `json:"max"`
}

// PatternViewRequestDTO carries parameters for computing a Pattern Trainer projection.
type PatternViewRequestDTO struct {
	ScaleID          string `json:"scaleId"`
	RootKey          string `json:"rootKey"`
	TeachingSystemID string `json:"teachingSystemId"`
	PositionIndex    int    `json:"positionIndex"`
	Stage            int    `json:"stage"`
}

// PatternViewDTO carries a Pattern Trainer projection and hint suppression metadata.
type PatternViewDTO struct {
	PositionsAvailable         bool                   `json:"positionsAvailable"`
	PositionsUnavailableReason string                 `json:"positionsUnavailableReason"`
	Stage                      int                    `json:"stage"`
	SuppressAnswerHints        bool                   `json:"suppressAnswerHints"`
	Projection                 FretboardProjectionDTO `json:"projection"`
}

// PositionConnectionRequestDTO carries parameters for adjacent position comparison.
type PositionConnectionRequestDTO struct {
	ScaleID          string `json:"scaleId"`
	RootKey          string `json:"rootKey"`
	TeachingSystemID string `json:"teachingSystemId"`
	PrimaryIndex     int    `json:"primaryIndex"`
	AdjacentIndex    int    `json:"adjacentIndex"`
}

// PositionConnectionDTO carries overlap locations and projection for Position Connection Mode.
type PositionConnectionDTO struct {
	PositionsAvailable         bool                   `json:"positionsAvailable"`
	PositionsUnavailableReason string                 `json:"positionsUnavailableReason"`
	PrimaryIndex               int                    `json:"primaryIndex"`
	AdjacentIndex              int                    `json:"adjacentIndex"`
	PrimaryLabel               string                 `json:"primaryLabel"`
	AdjacentLabel              string                 `json:"adjacentLabel"`
	SharedLocations            []FretLocationDTO      `json:"sharedLocations"`
	PrimaryOnlyLocations       []FretLocationDTO      `json:"primaryOnlyLocations"`
	AdjacentOnlyLocations      []FretLocationDTO      `json:"adjacentOnlyLocations"`
	Projection                 FretboardProjectionDTO `json:"projection"`
}

// StartPatternSessionRequestDTO carries parameters for starting a Stage 5 recall drill.
type StartPatternSessionRequestDTO struct {
	ScaleID          string `json:"scaleId"`
	RootKey          string `json:"rootKey"`
	TeachingSystemID string `json:"teachingSystemId"`
	PositionIndex    int    `json:"positionIndex"`
	QuestionCount    int    `json:"questionCount"`
}

// StartFretboardExerciseRequestDTO carries parameters for starting a Fretboard Trainer drill.
type StartFretboardExerciseRequestDTO struct {
	Category       string          `json:"category"`
	Difficulty     string          `json:"difficulty"`
	ScaleID        string          `json:"scaleId"`
	RootKey        string          `json:"rootKey"`
	StringRange    *StringRangeDTO `json:"stringRange"`
	FretRange      *FretRangeDTO   `json:"fretRange"`
	StrictSpelling *bool           `json:"strictSpelling"`
	QuestionCount  int             `json:"questionCount"`
}

// ExerciseQuestionDTO carries a sanitized drill prompt without expected answers.
type ExerciseQuestionDTO struct {
	Index             int              `json:"index"`
	Category          string           `json:"category"`
	PromptText        string           `json:"promptText"`
	TargetLocation    *FretLocationDTO `json:"targetLocation"`
	TargetPitchLabel  string           `json:"targetPitchLabel"`
	TargetDegreeLabel string           `json:"targetDegreeLabel"`
	StringRange       StringRangeDTO   `json:"stringRange"`
	FretRange         FretRangeDTO     `json:"fretRange"`
}

// ActiveSessionDTO carries active session metadata and sanitized prompts.
type ActiveSessionDTO struct {
	SessionID         string                `json:"sessionId"`
	Module            string                `json:"module"`
	Category          string                `json:"category"`
	Difficulty        string                `json:"difficulty"`
	StrictSpelling    bool                  `json:"strictSpelling"`
	ScaleID           string                `json:"scaleId"`
	ScaleName         string                `json:"scaleName"`
	RootKey           string                `json:"rootKey"`
	TeachingSystemID  string                `json:"teachingSystemId"`
	PositionIndex     int                   `json:"positionIndex"`
	TotalQuestions    int                   `json:"totalQuestions"`
	TuningID          string                `json:"tuningId"`
	TuningName        string                `json:"tuningName"`
	Strings           []StringSpecDTO       `json:"strings"`
	FretCount         int                   `json:"fretCount"`
	InlayFrets        []int                 `json:"inlayFrets"`
	StringRange       StringRangeDTO        `json:"stringRange"`
	FretRange         FretRangeDTO          `json:"fretRange"`
	PositionLocations []FretLocationDTO     `json:"positionLocations"`
	Questions         []ExerciseQuestionDTO `json:"questions"`
}

// SubmitAnswerRequestDTO carries a learner's submitted answer for grading.
type SubmitAnswerRequestDTO struct {
	SessionID      string            `json:"sessionId"`
	QuestionIndex  int               `json:"questionIndex"`
	SpelledNote    string            `json:"spelledNote"`
	Locations      []FretLocationDTO `json:"locations"`
	ResponseTimeMs int               `json:"responseTimeMs"`
}

// AnswerFeedbackDTO returns grading feedback after an answer is submitted.
type AnswerFeedbackDTO struct {
	QuestionIndex      int               `json:"questionIndex"`
	IsCorrect          bool              `json:"isCorrect"`
	Explanation        string            `json:"explanation"`
	ExpectedNote       string            `json:"expectedNote"`
	ExpectedLocations  []FretLocationDTO `json:"expectedLocations"`
	MatchedLocations   []FretLocationDTO `json:"matchedLocations"`
	MissedLocations    []FretLocationDTO `json:"missedLocations"`
	IncorrectLocations []FretLocationDTO `json:"incorrectLocations"`
	TotalAnswered      int               `json:"totalAnswered"`
	CorrectCount       int               `json:"correctCount"`
}

// SessionSummaryDTO summarizes a practice session lifecycle record.
type SessionSummaryDTO struct {
	ID               string  `json:"id"`
	Module           string  `json:"module"`
	Category         string  `json:"category"`
	ScaleID          string  `json:"scaleId"`
	ScaleName        string  `json:"scaleName"`
	RootKey          string  `json:"rootKey"`
	TeachingSystemID string  `json:"teachingSystemId"`
	PositionIndex    int     `json:"positionIndex"`
	Difficulty       string  `json:"difficulty"`
	Status           string  `json:"status"`
	StartedAt        string  `json:"startedAt"`
	EndedAt          string  `json:"endedAt"`
	DurationSec      int     `json:"durationSec"`
	TotalQuestions   int     `json:"totalQuestions"`
	CorrectCount     int     `json:"correctCount"`
	Accuracy         float64 `json:"accuracy"`
}

func toFretLocationDTOs(locs []music.FretLocation) []FretLocationDTO {
	out := make([]FretLocationDTO, len(locs))
	for i, loc := range locs {
		out[i] = FretLocationDTO{StringNumber: loc.StringNumber, Fret: loc.Fret}
	}
	return out
}

func toPatternViewDTO(out practiceapp.PatternViewOutput) PatternViewDTO {
	projDTO := toFretboardProjectionDTO(scaleapp.ProjectionOutput{
		Projection:                 out.Projection,
		InlayFrets:                 out.InlayFrets,
		PreferredAccidental:        out.PreferredAccidental,
		ReferenceA4Hz:              out.ReferenceA4Hz,
		PositionsAvailable:         out.PositionsAvailable,
		PositionsUnavailableReason: out.PositionsUnavailableReason,
	})
	return PatternViewDTO{
		PositionsAvailable:         out.PositionsAvailable,
		PositionsUnavailableReason: out.PositionsUnavailableReason,
		Stage:                      int(out.Stage),
		SuppressAnswerHints:        out.SuppressAnswerHints,
		Projection:                 projDTO,
	}
}

func toPositionConnectionDTO(out practiceapp.PositionConnectionOutput) PositionConnectionDTO {
	projDTO := toFretboardProjectionDTO(scaleapp.ProjectionOutput{
		Projection:                 out.Projection,
		InlayFrets:                 out.InlayFrets,
		PreferredAccidental:        out.PreferredAccidental,
		ReferenceA4Hz:              out.ReferenceA4Hz,
		PositionsAvailable:         out.PositionsAvailable,
		PositionsUnavailableReason: out.PositionsUnavailableReason,
	})
	return PositionConnectionDTO{
		PositionsAvailable:         out.PositionsAvailable,
		PositionsUnavailableReason: out.PositionsUnavailableReason,
		PrimaryIndex:               out.PrimaryIndex,
		AdjacentIndex:              out.AdjacentIndex,
		PrimaryLabel:               out.PrimaryLabel,
		AdjacentLabel:              out.AdjacentLabel,
		SharedLocations:            toFretLocationDTOs(out.Connection.SharedLocations),
		PrimaryOnlyLocations:       toFretLocationDTOs(out.Connection.PrimaryOnly),
		AdjacentOnlyLocations:      toFretLocationDTOs(out.Connection.AdjacentOnly),
		Projection:                 projDTO,
	}
}

func toActiveSessionDTO(out practiceapp.ActiveSessionOutput) ActiveSessionDTO {
	orderedStrings := slices.Clone(out.Strings)
	stringDTOs := make([]StringSpecDTO, len(orderedStrings))
	for i, s := range orderedStrings {
		stringDTOs[i] = StringSpecDTO{
			Number:        s.Number,
			OpenPitchMIDI: int(s.OpenPitch),
			Label:         s.Label,
		}
	}

	inlays := make([]int, len(out.InlayFrets))
	copy(inlays, out.InlayFrets)

	questions := make([]ExerciseQuestionDTO, len(out.Questions))
	for i, q := range out.Questions {
		var targetLoc *FretLocationDTO
		if q.TargetLocation != nil {
			targetLoc = &FretLocationDTO{
				StringNumber: q.TargetLocation.StringNumber,
				Fret:         q.TargetLocation.Fret,
			}
		}
		questions[i] = ExerciseQuestionDTO{
			Index:             q.Index,
			Category:          string(q.Category),
			PromptText:        q.PromptText,
			TargetLocation:    targetLoc,
			TargetPitchLabel:  q.TargetPitchLabel,
			TargetDegreeLabel: q.TargetDegreeLabel,
			StringRange:       StringRangeDTO{Min: q.StringRange.Min, Max: q.StringRange.Max},
			FretRange:         FretRangeDTO{Min: q.FretRange.Min, Max: q.FretRange.Max},
		}
	}

	return ActiveSessionDTO{
		SessionID:         out.Session.ID,
		Module:            string(out.Session.Module),
		Category:          string(out.Session.Category),
		Difficulty:        string(out.Session.Difficulty),
		StrictSpelling:    out.StrictSpelling,
		ScaleID:           out.Session.ScaleID,
		ScaleName:         out.ScaleName,
		RootKey:           out.Session.RootKey,
		TeachingSystemID:  out.Session.TeachingSystemID,
		PositionIndex:     out.Session.PositionIndex,
		TotalQuestions:    len(out.Questions),
		TuningID:          out.TuningID,
		TuningName:        out.TuningName,
		Strings:           stringDTOs,
		FretCount:         out.FretCount,
		InlayFrets:        inlays,
		StringRange:       StringRangeDTO{Min: out.StringRange.Min, Max: out.StringRange.Max},
		FretRange:         FretRangeDTO{Min: out.FretRange.Min, Max: out.FretRange.Max},
		PositionLocations: toFretLocationDTOs(out.PositionLocations),
		Questions:         questions,
	}
}

func toAnswerFeedbackDTO(out practiceapp.AnswerFeedbackOutput) AnswerFeedbackDTO {
	expectedNote := ""
	if out.Result.Expected.SpelledNote != nil {
		expectedNote = out.Result.Expected.SpelledNote.String()
	}
	return AnswerFeedbackDTO{
		QuestionIndex:      out.Result.QuestionIndex,
		IsCorrect:          out.Result.IsCorrect,
		Explanation:        out.Result.Explanation,
		ExpectedNote:       expectedNote,
		ExpectedLocations:  toFretLocationDTOs(out.Result.Expected.Locations),
		MatchedLocations:   toFretLocationDTOs(out.Result.MatchedLocations),
		MissedLocations:    toFretLocationDTOs(out.Result.MissedLocations),
		IncorrectLocations: toFretLocationDTOs(out.Result.IncorrectLocations),
		TotalAnswered:      out.TotalAnswered,
		CorrectCount:       out.CorrectCount,
	}
}

func toSessionSummaryDTO(sess practice.PracticeSession, scaleName string) SessionSummaryDTO {
	endedAt := ""
	if sess.EndedAt != nil {
		endedAt = sess.EndedAt.UTC().Format("2006-01-02T15:04:05.000Z")
	}
	accuracy := 0.0
	if sess.TotalQuestions > 0 {
		accuracy = float64(sess.CorrectCount) / float64(sess.TotalQuestions)
	}
	return SessionSummaryDTO{
		ID:               sess.ID,
		Module:           string(sess.Module),
		Category:         string(sess.Category),
		ScaleID:          sess.ScaleID,
		ScaleName:        scaleName,
		RootKey:          sess.RootKey,
		TeachingSystemID: sess.TeachingSystemID,
		PositionIndex:    sess.PositionIndex,
		Difficulty:       string(sess.Difficulty),
		Status:           string(sess.Status),
		StartedAt:        sess.StartedAt.UTC().Format("2006-01-02T15:04:05.000Z"),
		EndedAt:          endedAt,
		DurationSec:      sess.DurationSec,
		TotalQuestions:   sess.TotalQuestions,
		CorrectCount:     sess.CorrectCount,
		Accuracy:         accuracy,
	}
}
