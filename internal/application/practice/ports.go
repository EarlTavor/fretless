// Package practice defines application ports and use cases for Pattern Trainer
// views, Position Connection, and graded practice sessions with server-side answer secrecy.
package practice

import (
	"context"
	"fretless/internal/domain/music"
	"fretless/internal/domain/practice"
	"time"

	domainsettings "fretless/internal/domain/settings"
)

// MusicCatalog provides read-only access to static scales, tunings, and position strategies.
type MusicCatalog interface {
	GetScale(id string) (music.ScaleDefinition, error)
	GetTuning(id string) (music.Tuning, error)
	ListTeachingSystemsForTuning(scaleID string, tuning music.Tuning) ([]music.TeachingSystemAvailability, error)
	GetStrategy(id string) (music.PositionStrategy, error)
	InstantiateScale(scaleID string, root music.SpelledNote) (music.ScaleInstance, error)
}

// SettingsReader reads persisted application preferences.
type SettingsReader interface {
	GetSettings(ctx context.Context) (domainsettings.AppSettings, error)
}

// SessionRepository persists practice sessions and graded attempts.
type SessionRepository interface {
	CreateSession(ctx context.Context, session practice.PracticeSession) error
	GetSession(ctx context.Context, id string) (practice.PracticeSession, error)
	RecordAttempt(ctx context.Context, attempt practice.ExerciseAttempt) error
	FinalizeSession(ctx context.Context, id string, status practice.SessionStatus, endedAt time.Time, durationSec int) (practice.PracticeSession, error)
}

// PatternViewQuery specifies inputs for viewing a scale pattern in Learning or Memorization stages.
type PatternViewQuery struct {
	ScaleID          string
	RootKey          string
	TeachingSystemID string
	PositionIndex    int
	Stage            practice.MemorizationStage
}

// PatternViewOutput bundles a projected pattern view with tuning compatibility and hint flags.
type PatternViewOutput struct {
	Projection                 music.FretboardProjection
	InlayFrets                 []int
	PreferredAccidental        string
	ReferenceA4Hz              float64
	PositionsAvailable         bool
	PositionsUnavailableReason string
	Stage                      practice.MemorizationStage
	SuppressAnswerHints        bool
}

// PositionConnectionQuery specifies inputs for comparing two adjacent scale positions.
type PositionConnectionQuery struct {
	ScaleID          string
	RootKey          string
	TeachingSystemID string
	PrimaryIndex     int
	AdjacentIndex    int
}

// PositionConnectionOutput bundles the aligned connection projection and overlap sets.
type PositionConnectionOutput struct {
	Projection                 music.FretboardProjection
	InlayFrets                 []int
	PreferredAccidental        string
	ReferenceA4Hz              float64
	PositionsAvailable         bool
	PositionsUnavailableReason string
	PrimaryIndex               int
	AdjacentIndex              int
	PrimaryLabel               string
	AdjacentLabel              string
	Connection                 music.PositionConnection
}

// StartPatternSessionInput specifies inputs for launching a Stage 5 position-scoped recall drill.
type StartPatternSessionInput struct {
	ScaleID          string
	RootKey          string
	TeachingSystemID string
	PositionIndex    int
	QuestionCount    int
}

// StartFretboardExerciseInput specifies inputs for launching a Fretboard Trainer drill.
type StartFretboardExerciseInput struct {
	Category       practice.ExerciseCategory
	Difficulty     practice.DifficultyLevel
	ScaleID        string
	RootKey        string
	StringRange    *music.StringRange
	FretRange      *music.FretRange
	StrictSpelling *bool
	QuestionCount  int
}

// ActiveSessionOutput carries sanitized session metadata and prompts without expected answers.
type ActiveSessionOutput struct {
	Session           practice.PracticeSession
	ScaleName         string
	StrictSpelling    bool
	TuningID          string
	TuningName        string
	Strings           []music.StringSpec
	FretCount         int
	InlayFrets        []int
	StringRange       music.StringRange
	FretRange         music.FretRange
	PositionLocations []music.FretLocation
	Questions         []practice.ExerciseQuestion
}

// SubmitAnswerInput carries a learner's answer for one active question.
type SubmitAnswerInput struct {
	SessionID      string
	QuestionIndex  int
	SpelledNote    string
	Locations      []music.FretLocation
	ResponseTimeMs int
}

// AnswerFeedbackOutput returns evaluation details and running session progress.
type AnswerFeedbackOutput struct {
	Result        practice.EvaluationResult
	TotalAnswered int
	CorrectCount  int
}
