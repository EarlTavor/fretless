// Package practice defines pure-Go rules for pattern memorization, fretboard
// exercise generation, answer evaluation, position connections, and dashboard summaries.
package practice

import (
	"fmt"
	"fretless/internal/domain"
	"fretless/internal/domain/music"
	"time"
)

const (
	// MinQuestionCount is the minimum supported exercise session length.
	MinQuestionCount = 5
	// MaxQuestionCount is the maximum supported exercise session length.
	MaxQuestionCount = 50
	// DefaultDashboardMaxItems is the default row cap for dashboard recent lists.
	DefaultDashboardMaxItems = 5
)

// PracticeModule identifies which graded practice module owns a session.
type PracticeModule string //nolint:revive // Matches domain model ubiquitous language.

// Supported practice modules.
const (
	ModulePatternTrainer   PracticeModule = "pattern_trainer"
	ModuleFretboardTrainer PracticeModule = "fretboard_trainer"
)

// ExerciseCategory identifies a fretboard or pattern drill type.
type ExerciseCategory string

// Supported exercise categories.
const (
	CategoryNoteID   ExerciseCategory = "note_id"
	CategoryFindNote ExerciseCategory = "find_note"
	CategoryScaleID  ExerciseCategory = "scale_id"
	CategoryDegreeID ExerciseCategory = "degree_id"
)

// DifficultyLevel controls default exercise ranges and key accidental complexity.
type DifficultyLevel string

// Supported difficulty levels.
const (
	DifficultyBeginner     DifficultyLevel = "beginner"
	DifficultyIntermediate DifficultyLevel = "intermediate"
	DifficultyAdvanced     DifficultyLevel = "advanced"
)

// PatternTrainerMode identifies the active Pattern Trainer workflow.
type PatternTrainerMode string

// Supported Pattern Trainer modes.
const (
	ModeLearning           PatternTrainerMode = "learning"
	ModeMemorization       PatternTrainerMode = "memorization"
	ModePositionConnection PatternTrainerMode = "position_connection"
)

// MemorizationStage identifies a directly selectable Pattern Trainer stage (1..5).
type MemorizationStage uint8

// Supported Pattern Trainer memorization stages.
const (
	StageAllNoteNames  MemorizationStage = 1
	StageDegreesOnly   MemorizationStage = 2
	StageDegreesHidden MemorizationStage = 3
	StagePatternOnly   MemorizationStage = 4
	StageManualRecall  MemorizationStage = 5
)

// SessionStatus represents the lifecycle state of a practice session.
type SessionStatus string

// Supported practice session statuses.
const (
	StatusInProgress SessionStatus = "in_progress"
	StatusCompleted  SessionStatus = "completed"
	StatusAbandoned  SessionStatus = "abandoned"
)

// QuickResumeKind distinguishes scale exploration vs graded practice resume targets.
type QuickResumeKind string

// Supported quick-resume target kinds.
const (
	QuickResumeScale   QuickResumeKind = "scale"
	QuickResumeSession QuickResumeKind = "session"
)

// AllExerciseCategories returns the canonical ordered list of exercise categories.
func AllExerciseCategories() []ExerciseCategory {
	return []ExerciseCategory{
		CategoryNoteID,
		CategoryFindNote,
		CategoryScaleID,
		CategoryDegreeID,
	}
}

// ValidateCategory checks whether c is a supported ExerciseCategory.
func ValidateCategory(c ExerciseCategory) error {
	switch c {
	case CategoryNoteID, CategoryFindNote, CategoryScaleID, CategoryDegreeID:
		return nil
	default:
		return fmt.Errorf("%w: invalid exercise category %q", domain.ErrInvalidInput, c)
	}
}

// ValidateDifficulty checks whether d is a supported DifficultyLevel.
func ValidateDifficulty(d DifficultyLevel) error {
	switch d {
	case DifficultyBeginner, DifficultyIntermediate, DifficultyAdvanced:
		return nil
	default:
		return fmt.Errorf("%w: invalid difficulty %q", domain.ErrInvalidInput, d)
	}
}

// ValidateMemorizationStage checks whether s is within [1, 5].
func ValidateMemorizationStage(s MemorizationStage) error {
	switch s {
	case StageAllNoteNames, StageDegreesOnly, StageDegreesHidden, StagePatternOnly, StageManualRecall:
		return nil
	default:
		return fmt.Errorf("%w: invalid memorization stage %d", domain.ErrInvalidInput, s)
	}
}

// DifficultyPreset holds default range and key constraints for a difficulty level.
type DifficultyPreset struct {
	Level       DifficultyLevel
	StringRange music.StringRange
	FretRange   music.FretRange
}

// ExerciseConfig specifies inputs required to generate a sequence of questions.
type ExerciseConfig struct {
	Category      ExerciseCategory
	Difficulty    DifficultyLevel
	StringRange   music.StringRange
	FretRange     music.FretRange
	QuestionCount int
}

// ExerciseAnswer represents either a spelled note (note_id) or a set of fretboard locations.
type ExerciseAnswer struct {
	SpelledNote *music.SpelledNote
	Locations   []music.FretLocation
}

// ExerciseQuestion holds a generated drill prompt together with its server-side expected answer.
type ExerciseQuestion struct {
	Index             int
	Category          ExerciseCategory
	PromptText        string
	TargetLocation    *music.FretLocation
	TargetPitchLabel  string
	TargetDegreeLabel string
	StringRange       music.StringRange
	FretRange         music.FretRange
	Expected          ExerciseAnswer
}

// EvaluationResult contains grading details returned after submitting an answer.
type EvaluationResult struct {
	QuestionIndex      int
	IsCorrect          bool
	Explanation        string
	Expected           ExerciseAnswer
	MatchedLocations   []music.FretLocation
	MissedLocations    []music.FretLocation
	IncorrectLocations []music.FretLocation
}

// PracticeSession records metadata and aggregate progress for a trainer session.
type PracticeSession struct { //nolint:revive // Matches domain model ubiquitous language.
	ID               string
	Module           PracticeModule
	Category         ExerciseCategory
	ScaleID          string
	RootKey          string
	TeachingSystemID string
	PositionIndex    int
	Difficulty       DifficultyLevel
	Status           SessionStatus
	StartedAt        time.Time
	EndedAt          *time.Time
	DurationSec      int
	TotalQuestions   int
	CorrectCount     int
}

// ExerciseAttempt records one graded answer within a PracticeSession.
type ExerciseAttempt struct {
	SessionID      string
	QuestionIndex  int
	Category       ExerciseCategory
	PromptJSON     string
	ExpectedJSON   string
	SubmittedJSON  string
	IsCorrect      bool
	ResponseTimeMs int
	AnsweredAt     time.Time
}

// StudyRecord represents a recently studied scale selection tuple.
type StudyRecord struct {
	ScaleID          string
	RootKey          string
	TeachingSystemID string
	LastStudiedAt    time.Time
}

// AttemptTally counts total and correct graded attempts for a category.
type AttemptTally struct {
	TotalCount   int
	CorrectCount int
}

// CompletedStats aggregates totals across all completed practice sessions.
type CompletedStats struct {
	TotalSessions    int
	TotalDurationSec int
	TotalQuestions   int
	TotalCorrect     int
	ByCategory       map[ExerciseCategory]AttemptTally
}

// CategoryAccuracy pairs an ExerciseCategory with its computed accuracy ratio [0, 1].
type CategoryAccuracy struct {
	Category     ExerciseCategory
	TotalCount   int
	CorrectCount int
	Accuracy     float64
}

// QuickResumeTarget identifies the most recent study or completed practice activity.
type QuickResumeTarget struct {
	Kind             QuickResumeKind
	Timestamp        time.Time
	ScaleID          string
	RootKey          string
	TeachingSystemID string
	Module           PracticeModule
	Category         ExerciseCategory
	Difficulty       DifficultyLevel
	PositionIndex    int
}

// DashboardSummary is the minimal progress read model displayed on the Dashboard.
type DashboardSummary struct {
	TotalPracticeDurationSec int
	TotalCompletedSessions   int
	TotalQuestionsAnswered   int
	TotalCorrectAnswers      int
	OverallAccuracy          float64
	CategoryAccuracies       []CategoryAccuracy
	RecentScales             []StudyRecord
	RecentSessions           []PracticeSession
	QuickResumeTarget        *QuickResumeTarget
}

// PositionConnectionView pairs aligned adjacent positions with their classified overlap.
type PositionConnectionView struct {
	PrimaryPosition  music.ScalePosition
	AdjacentPosition music.ScalePosition
	Connection       music.PositionConnection
}
