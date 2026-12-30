package wails

import (
	"context"
	"fretless/internal/domain"
	"fretless/internal/domain/music"
	"fretless/internal/domain/practice"

	practiceapp "fretless/internal/application/practice"
)

// PracticeService exposes Pattern Trainer and Fretboard Trainer RPC methods over Wails v3 IPC.
type PracticeService struct {
	useCases *practiceapp.UseCases
}

// NewPracticeService constructs a PracticeService with explicit practice use cases.
func NewPracticeService(useCases *practiceapp.UseCases) *PracticeService {
	return &PracticeService{useCases: useCases}
}

// GetPatternView returns a Pattern Trainer projection for Learning or Memorization stages 1..4.
func (s *PracticeService) GetPatternView(req PatternViewRequestDTO) (PatternViewDTO, error) {
	if req.Stage < 0 || req.Stage > 5 {
		return PatternViewDTO{}, translateError(domain.ErrInvalidInput)
	}
	out, err := s.useCases.GetPatternView(context.Background(), practiceapp.PatternViewQuery{
		ScaleID:          req.ScaleID,
		RootKey:          req.RootKey,
		TeachingSystemID: req.TeachingSystemID,
		PositionIndex:    req.PositionIndex,
		Stage:            practice.MemorizationStage(req.Stage),
	})
	if err != nil {
		return PatternViewDTO{}, translateError(err)
	}
	return toPatternViewDTO(out), nil
}

// GetPositionConnection returns overlap data and projection for two adjacent positions.
func (s *PracticeService) GetPositionConnection(req PositionConnectionRequestDTO) (PositionConnectionDTO, error) {
	out, err := s.useCases.GetPositionConnection(context.Background(), practiceapp.PositionConnectionQuery{
		ScaleID:          req.ScaleID,
		RootKey:          req.RootKey,
		TeachingSystemID: req.TeachingSystemID,
		PrimaryIndex:     req.PrimaryIndex,
		AdjacentIndex:    req.AdjacentIndex,
	})
	if err != nil {
		return PositionConnectionDTO{}, translateError(err)
	}
	return toPositionConnectionDTO(out), nil
}

// StartPatternSession starts a graded Stage 5 recall drill scoped to the selected position.
func (s *PracticeService) StartPatternSession(req StartPatternSessionRequestDTO) (ActiveSessionDTO, error) {
	out, err := s.useCases.StartPatternSession(context.Background(), practiceapp.StartPatternSessionInput{
		ScaleID:          req.ScaleID,
		RootKey:          req.RootKey,
		TeachingSystemID: req.TeachingSystemID,
		PositionIndex:    req.PositionIndex,
		QuestionCount:    req.QuestionCount,
	})
	if err != nil {
		return ActiveSessionDTO{}, translateError(err)
	}
	return toActiveSessionDTO(out), nil
}

// StartFretboardExercise starts a randomized Fretboard Trainer session.
func (s *PracticeService) StartFretboardExercise(req StartFretboardExerciseRequestDTO) (ActiveSessionDTO, error) {
	var strRange *music.StringRange
	if req.StringRange != nil {
		strRange = &music.StringRange{Min: req.StringRange.Min, Max: req.StringRange.Max}
	}
	var fretRange *music.FretRange
	if req.FretRange != nil {
		fretRange = &music.FretRange{Min: req.FretRange.Min, Max: req.FretRange.Max}
	}

	out, err := s.useCases.StartFretboardExercise(context.Background(), practiceapp.StartFretboardExerciseInput{
		Category:       practice.ExerciseCategory(req.Category),
		Difficulty:     practice.DifficultyLevel(req.Difficulty),
		ScaleID:        req.ScaleID,
		RootKey:        req.RootKey,
		StringRange:    strRange,
		FretRange:      fretRange,
		StrictSpelling: req.StrictSpelling,
		QuestionCount:  req.QuestionCount,
	})
	if err != nil {
		return ActiveSessionDTO{}, translateError(err)
	}
	return toActiveSessionDTO(out), nil
}

// SubmitExerciseAnswer grades one answer against server-side session state.
func (s *PracticeService) SubmitExerciseAnswer(req SubmitAnswerRequestDTO) (AnswerFeedbackDTO, error) {
	locs := make([]music.FretLocation, len(req.Locations))
	for i, loc := range req.Locations {
		locs[i] = music.FretLocation{StringNumber: loc.StringNumber, Fret: loc.Fret}
	}

	out, err := s.useCases.SubmitExerciseAnswer(context.Background(), practiceapp.SubmitAnswerInput{
		SessionID:      req.SessionID,
		QuestionIndex:  req.QuestionIndex,
		SpelledNote:    req.SpelledNote,
		Locations:      locs,
		ResponseTimeMs: req.ResponseTimeMs,
	})
	if err != nil {
		return AnswerFeedbackDTO{}, translateError(err)
	}
	return toAnswerFeedbackDTO(out), nil
}

// CompleteSession finalizes an active session as completed.
func (s *PracticeService) CompleteSession(sessionID string) (SessionSummaryDTO, error) {
	sess, err := s.useCases.CompleteSession(context.Background(), sessionID)
	if err != nil {
		return SessionSummaryDTO{}, translateError(err)
	}
	return toSessionSummaryDTO(sess, ""), nil
}

// AbandonSession finalizes an active session as abandoned.
func (s *PracticeService) AbandonSession(sessionID string) (SessionSummaryDTO, error) {
	sess, err := s.useCases.AbandonSession(context.Background(), sessionID)
	if err != nil {
		return SessionSummaryDTO{}, translateError(err)
	}
	return toSessionSummaryDTO(sess, ""), nil
}
