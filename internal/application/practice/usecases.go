package practice

import (
	"context"
	"crypto/rand"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"fretless/internal/domain"
	"fretless/internal/domain/music"
	"fretless/internal/domain/practice"
	mrand "math/rand/v2"
	"slices"
	"sync"
	"time"

	domainsettings "fretless/internal/domain/settings"
)

type activeSession struct {
	session        practice.PracticeSession
	tuning         music.Tuning
	strictSpelling bool
	questions      []practice.ExerciseQuestion
	answered       map[int]bool
	correctCount   int
}

// UseCases coordinates Pattern Trainer views and stateful practice sessions.
type UseCases struct {
	catalog  MusicCatalog
	settings SettingsReader
	repo     SessionRepository
	now      func() time.Time
	newID    func() (string, error)
	newRNG   func() *mrand.Rand

	mu     sync.Mutex
	active map[string]*activeSession
}

// NewUseCases constructs a practice UseCases coordinator with explicit dependencies.
func NewUseCases(catalog MusicCatalog, settings SettingsReader, repo SessionRepository) *UseCases {
	return &UseCases{
		catalog:  catalog,
		settings: settings,
		repo:     repo,
		now:      func() time.Time { return time.Now().UTC() },
		newID:    generateSessionID,
		newRNG:   defaultRNG,
		active:   make(map[string]*activeSession),
	}
}

// WithClock overrides the clock used for session timestamps.
func (uc *UseCases) WithClock(fn func() time.Time) *UseCases {
	if fn != nil {
		uc.now = fn
	}
	return uc
}

// WithIDGenerator overrides the session ID generator.
func (uc *UseCases) WithIDGenerator(fn func() (string, error)) *UseCases {
	if fn != nil {
		uc.newID = fn
	}
	return uc
}

// WithRNG overrides the PRNG factory used for question generation.
func (uc *UseCases) WithRNG(fn func() *mrand.Rand) *UseCases {
	if fn != nil {
		uc.newRNG = fn
	}
	return uc
}

func generateSessionID() (string, error) {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", fmt.Errorf("generate session id: %w", err)
	}
	b[6] = (b[6] & 0x0f) | 0x40
	b[8] = (b[8] & 0x3f) | 0x80
	return hex.EncodeToString(b[:]), nil
}

func defaultRNG() *mrand.Rand {
	var seed [16]byte
	_, _ = rand.Read(seed[:])
	s1 := binary.LittleEndian.Uint64(seed[:8])
	s2 := binary.LittleEndian.Uint64(seed[8:])
	return mrand.New(mrand.NewPCG(s1, s2)) //nolint:gosec // Non-cryptographic PRNG for shuffling practice questions.
}

// GetPatternView computes a Pattern Trainer projection for Learning or Memorization stages 1..4.
func (uc *UseCases) GetPatternView(ctx context.Context, query PatternViewQuery) (PatternViewOutput, error) {
	stage := query.Stage
	if stage == 0 {
		stage = practice.StageAllNoteNames
	}
	if err := practice.ValidateMemorizationStage(stage); err != nil {
		return PatternViewOutput{}, err
	}

	inst, instrument, cfg, err := uc.resolveScaleAndInstrument(ctx, query.ScaleID, query.RootKey)
	if err != nil {
		return PatternViewOutput{}, err
	}

	strategy, available, reason, err := uc.resolveStrategy(inst.Definition, instrument.Tuning, query.TeachingSystemID)
	if err != nil {
		return PatternViewOutput{}, err
	}

	labelMode := stageLabelMode(stage)
	suppressHints := stage == practice.StageDegreesHidden || stage == practice.StagePatternOnly || stage == practice.StageManualRecall

	if !available {
		proj, projErr := music.ProjectFretboard(music.ProjectionRequest{
			Instance:      inst,
			Instrument:    instrument,
			ViewMode:      music.ViewModeFull,
			LabelMode:     music.LabelModeNote,
			ReferenceA4Hz: cfg.Audio.ReferenceA4Hz,
		})
		if projErr != nil {
			return PatternViewOutput{}, projErr
		}
		return PatternViewOutput{
			Projection:                 proj,
			InlayFrets:                 music.InlayFrets(instrument.FretCount),
			PreferredAccidental:        string(cfg.Fretboard.PreferredAccidental),
			ReferenceA4Hz:              cfg.Audio.ReferenceA4Hz,
			PositionsAvailable:         false,
			PositionsUnavailableReason: reason,
			Stage:                      stage,
			SuppressAnswerHints:        false,
		}, nil
	}

	proj, err := music.ProjectFretboard(music.ProjectionRequest{
		Instance:       inst,
		Instrument:     instrument,
		Strategy:       strategy,
		ViewMode:       music.ViewModePosition,
		LabelMode:      labelMode,
		ActivePosition: query.PositionIndex,
		ReferenceA4Hz:  cfg.Audio.ReferenceA4Hz,
	})
	if err != nil {
		return PatternViewOutput{}, err
	}

	proj.Notes = filterPatternNotes(proj.Notes, stage)
	return PatternViewOutput{
		Projection:          proj,
		InlayFrets:          music.InlayFrets(instrument.FretCount),
		PreferredAccidental: string(cfg.Fretboard.PreferredAccidental),
		ReferenceA4Hz:       cfg.Audio.ReferenceA4Hz,
		PositionsAvailable:  true,
		Stage:               stage,
		SuppressAnswerHints: suppressHints,
	}, nil
}

func stageLabelMode(stage practice.MemorizationStage) music.LabelMode {
	switch stage {
	case practice.StageAllNoteNames:
		return music.LabelModeNote
	case practice.StageDegreesOnly:
		return music.LabelModeDegree
	case practice.StageDegreesHidden, practice.StagePatternOnly, practice.StageManualRecall:
		return music.LabelModeHidden
	default:
		return music.LabelModeNote
	}
}

func filterPatternNotes(notes []music.ProjectedNote, stage practice.MemorizationStage) []music.ProjectedNote {
	filtered := make([]music.ProjectedNote, 0, len(notes))
	for _, n := range notes {
		if n.PositionID == 0 {
			continue
		}
		if stage == practice.StagePatternOnly && (n.Degree == nil || !n.Degree.IsRoot) {
			continue
		}
		filtered = append(filtered, n)
	}
	return filtered
}

// GetPositionConnection computes aligned overlap data for two adjacent positions.
func (uc *UseCases) GetPositionConnection(ctx context.Context, query PositionConnectionQuery) (PositionConnectionOutput, error) {
	inst, instrument, cfg, err := uc.resolveScaleAndInstrument(ctx, query.ScaleID, query.RootKey)
	if err != nil {
		return PositionConnectionOutput{}, err
	}

	strategy, available, reason, err := uc.resolveStrategy(inst.Definition, instrument.Tuning, query.TeachingSystemID)
	if err != nil {
		return PositionConnectionOutput{}, err
	}
	if !available {
		proj, projErr := music.ProjectFretboard(music.ProjectionRequest{
			Instance:      inst,
			Instrument:    instrument,
			ViewMode:      music.ViewModeFull,
			LabelMode:     music.LabelModeNote,
			ReferenceA4Hz: cfg.Audio.ReferenceA4Hz,
		})
		if projErr != nil {
			return PositionConnectionOutput{}, projErr
		}
		return PositionConnectionOutput{
			Projection:                 proj,
			InlayFrets:                 music.InlayFrets(instrument.FretCount),
			PreferredAccidental:        string(cfg.Fretboard.PreferredAccidental),
			ReferenceA4Hz:              cfg.Audio.ReferenceA4Hz,
			PositionsAvailable:         false,
			PositionsUnavailableReason: reason,
		}, nil
	}

	positions, err := strategy.Generate(inst, instrument)
	if err != nil {
		return PositionConnectionOutput{}, err
	}

	primaryIdx := query.PrimaryIndex
	adjacentIdx := query.AdjacentIndex
	if primaryIdx == 0 {
		primaryIdx = 1
	}
	if adjacentIdx == 0 {
		adjacentIdx = 2
	}

	view, err := practice.BuildPositionConnectionView(positions, primaryIdx, adjacentIdx, instrument.FretCount)
	if err != nil {
		return PositionConnectionOutput{}, err
	}

	notes, err := buildConnectionNotes(inst, instrument, cfg.Audio.ReferenceA4Hz, view.Connection)
	if err != nil {
		return PositionConnectionOutput{}, err
	}

	focusMin := max(0, min(view.PrimaryPosition.FretRange.Min, view.AdjacentPosition.FretRange.Min)-1)
	focusMax := min(instrument.FretCount, max(view.PrimaryPosition.FretRange.Max, view.AdjacentPosition.FretRange.Max)+1)

	proj := music.FretboardProjection{
		Scale:              inst,
		Instrument:         instrument,
		TeachingSystemID:   strategy.System().ID,
		ViewMode:           music.ViewModePosition,
		LabelMode:          music.LabelModeNote,
		ActivePosition:     view.PrimaryPosition.Index,
		ViewportFocusRange: music.FretRange{Min: focusMin, Max: focusMax},
		Positions:          positions,
		Notes:              notes,
	}

	return PositionConnectionOutput{
		Projection:          proj,
		InlayFrets:          music.InlayFrets(instrument.FretCount),
		PreferredAccidental: string(cfg.Fretboard.PreferredAccidental),
		ReferenceA4Hz:       cfg.Audio.ReferenceA4Hz,
		PositionsAvailable:  true,
		PrimaryIndex:        view.PrimaryPosition.Index,
		AdjacentIndex:       view.AdjacentPosition.Index,
		PrimaryLabel:        view.PrimaryPosition.Label,
		AdjacentLabel:       view.AdjacentPosition.Label,
		Connection:          view.Connection,
	}, nil
}

func buildConnectionNotes(
	inst music.ScaleInstance,
	instrument music.InstrumentConfig,
	refA4 float64,
	conn music.PositionConnection,
) ([]music.ProjectedNote, error) {
	totalCap := len(conn.SharedLocations) + len(conn.PrimaryOnly) + len(conn.AdjacentOnly)
	seen := make(map[music.FretLocation]bool, totalCap)
	groups := [][]music.FretLocation{conn.SharedLocations, conn.PrimaryOnly, conn.AdjacentOnly}
	notes := make([]music.ProjectedNote, 0, totalCap)

	for _, group := range groups {
		for _, loc := range group {
			if seen[loc] {
				continue
			}
			seen[loc] = true
			midi, err := music.PitchAt(instrument.Tuning, loc)
			if err != nil {
				return nil, err
			}
			freq, err := music.MIDIToFreq(midi, refA4)
			if err != nil {
				return nil, err
			}
			note, ok := inst.NoteOf(midi.PitchClass())
			if !ok {
				continue
			}
			deg := note.Degree
			state := music.NoteStateScale
			if deg.IsRoot {
				state = music.NoteStateRoot
			}
			notes = append(notes, music.ProjectedNote{
				Location:   loc,
				Pitch:      midi,
				Spelled:    note.Spelled,
				Octave:     note.Spelled.SpelledOctave(midi),
				Frequency:  freq,
				Degree:     &deg,
				State:      state,
				PositionID: conn.PrimaryIndex,
			})
		}
	}

	return notes, nil
}

// StartPatternSession starts a Stage 5 graded recall session scoped to one scale position.
func (uc *UseCases) StartPatternSession(ctx context.Context, input StartPatternSessionInput) (ActiveSessionOutput, error) {
	inst, instrument, cfg, err := uc.resolveScaleAndInstrument(ctx, input.ScaleID, input.RootKey)
	if err != nil {
		return ActiveSessionOutput{}, err
	}

	strategy, available, _, err := uc.resolveStrategy(inst.Definition, instrument.Tuning, input.TeachingSystemID)
	if err != nil {
		return ActiveSessionOutput{}, err
	}
	if !available {
		return ActiveSessionOutput{}, fmt.Errorf("%w: no compatible teaching system for %s in %s", domain.ErrIncompatibleStrategy, inst.Definition.ID, instrument.Tuning.ID)
	}

	positions, err := strategy.Generate(inst, instrument)
	if err != nil {
		return ActiveSessionOutput{}, err
	}
	posIdx := input.PositionIndex
	if posIdx == 0 {
		posIdx = 1
	}
	if posIdx < 1 || posIdx > len(positions) {
		return ActiveSessionOutput{}, fmt.Errorf("%w: position index %d out of range [1, %d]", domain.ErrInvalidInput, posIdx, len(positions))
	}
	pos := positions[posIdx-1]

	qCount := input.QuestionCount
	if qCount == 0 {
		qCount = cfg.Practice.DefaultQuestionCount
	}
	strRange := music.StringRange{Min: 1, Max: len(instrument.Tuning.Strings)}

	exCfg := practice.ExerciseConfig{
		Category:      practice.CategoryNoteID,
		Difficulty:    practice.DifficultyLevel(cfg.Practice.DefaultDifficulty),
		StringRange:   strRange,
		FretRange:     pos.FretRange,
		QuestionCount: qCount,
	}
	questions, err := practice.GenerateQuestions(exCfg, instrument, &inst, pos.Locations, string(cfg.Fretboard.PreferredAccidental), uc.newRNG())
	if err != nil {
		return ActiveSessionOutput{}, err
	}

	return uc.startAndPersistSession(
		ctx,
		practice.ModulePatternTrainer,
		exCfg,
		instrument,
		inst.Definition.ID,
		inst.Definition.Name,
		inst.Root.String(),
		strategy.System().ID,
		pos.Index,
		cfg.Practice.StrictSpelling,
		pos.Locations,
		questions,
	)
}

// StartFretboardExercise starts a Fretboard Trainer session across any supported tuning.
func (uc *UseCases) StartFretboardExercise(ctx context.Context, input StartFretboardExerciseInput) (ActiveSessionOutput, error) {
	cfg, err := uc.settings.GetSettings(ctx)
	if err != nil {
		return ActiveSessionOutput{}, fmt.Errorf("load settings: %w", err)
	}
	tuning, err := uc.catalog.GetTuning(cfg.Fretboard.TuningID)
	if err != nil {
		return ActiveSessionOutput{}, err
	}
	instrument := music.InstrumentConfig{Tuning: tuning, FretCount: cfg.Fretboard.FretCount}

	difficulty := input.Difficulty
	if difficulty == "" {
		difficulty = practice.DifficultyLevel(cfg.Practice.DefaultDifficulty)
	}
	preset := practice.PresetForDifficulty(difficulty, instrument)

	strRange := preset.StringRange
	if input.StringRange != nil {
		strRange = *input.StringRange
	}
	fretRange := preset.FretRange
	if input.FretRange != nil {
		fretRange = *input.FretRange
	}
	qCount := input.QuestionCount
	if qCount == 0 {
		qCount = cfg.Practice.DefaultQuestionCount
	}
	strict := cfg.Practice.StrictSpelling
	if input.StrictSpelling != nil {
		strict = *input.StrictSpelling
	}

	var (
		instPtr   *music.ScaleInstance
		scaleID   string
		scaleName string
		rootKey   string
	)
	instPtr, scaleID, scaleName, rootKey, err = uc.resolveOptionalExerciseScale(input)
	if err != nil {
		return ActiveSessionOutput{}, err
	}

	exCfg := practice.ExerciseConfig{
		Category:      input.Category,
		Difficulty:    difficulty,
		StringRange:   strRange,
		FretRange:     fretRange,
		QuestionCount: qCount,
	}
	questions, err := practice.GenerateQuestions(exCfg, instrument, instPtr, nil, string(cfg.Fretboard.PreferredAccidental), uc.newRNG())
	if err != nil {
		return ActiveSessionOutput{}, err
	}

	return uc.startAndPersistSession(
		ctx,
		practice.ModuleFretboardTrainer,
		exCfg,
		instrument,
		scaleID,
		scaleName,
		rootKey,
		"",
		0,
		strict,
		nil,
		questions,
	)
}

func (uc *UseCases) resolveOptionalExerciseScale(input StartFretboardExerciseInput) (instPtr *music.ScaleInstance, scaleID, scaleName, rootKey string, err error) {
	if input.ScaleID == "" && input.Category != practice.CategoryScaleID && input.Category != practice.CategoryDegreeID {
		return nil, "", "", "", nil
	}
	if input.ScaleID == "" || input.RootKey == "" {
		return nil, "", "", "", fmt.Errorf("%w: scaleId and rootKey are required for %s", domain.ErrInvalidInput, input.Category)
	}
	root, parseErr := music.ParseSpelledNote(input.RootKey)
	if parseErr != nil {
		return nil, "", "", "", parseErr
	}
	inst, instErr := uc.catalog.InstantiateScale(input.ScaleID, root)
	if instErr != nil {
		return nil, "", "", "", instErr
	}
	return &inst, inst.Definition.ID, inst.Definition.Name, inst.Root.String(), nil
}

func (uc *UseCases) startAndPersistSession(
	ctx context.Context,
	module practice.PracticeModule,
	exCfg practice.ExerciseConfig,
	instrument music.InstrumentConfig,
	scaleID, scaleName, rootKey, teachingSystemID string,
	positionIndex int,
	strictSpelling bool,
	positionLocations []music.FretLocation,
	questions []practice.ExerciseQuestion,
) (ActiveSessionOutput, error) {
	id, err := uc.newID()
	if err != nil {
		return ActiveSessionOutput{}, err
	}
	session := practice.PracticeSession{
		ID:               id,
		Module:           module,
		Category:         exCfg.Category,
		ScaleID:          scaleID,
		RootKey:          rootKey,
		TeachingSystemID: teachingSystemID,
		PositionIndex:    positionIndex,
		Difficulty:       exCfg.Difficulty,
		Status:           practice.StatusInProgress,
		StartedAt:        uc.now().UTC(),
	}
	if err := uc.repo.CreateSession(ctx, session); err != nil {
		return ActiveSessionOutput{}, err
	}

	uc.mu.Lock()
	uc.active[id] = &activeSession{
		session:        session,
		tuning:         instrument.Tuning,
		strictSpelling: strictSpelling,
		questions:      slices.Clone(questions),
		answered:       make(map[int]bool, len(questions)),
	}
	uc.mu.Unlock()

	sanitized := make([]practice.ExerciseQuestion, len(questions))
	for i, q := range questions {
		sanitized[i] = sanitizeQuestion(q)
	}

	return ActiveSessionOutput{
		Session:           session,
		ScaleName:         scaleName,
		StrictSpelling:    strictSpelling,
		TuningID:          instrument.Tuning.ID,
		TuningName:        instrument.Tuning.Name,
		Strings:           orderedHighToLow(instrument.Tuning),
		FretCount:         instrument.FretCount,
		InlayFrets:        music.InlayFrets(instrument.FretCount),
		StringRange:       exCfg.StringRange,
		FretRange:         exCfg.FretRange,
		PositionLocations: slices.Clone(positionLocations),
		Questions:         sanitized,
	}, nil
}

func sanitizeQuestion(q practice.ExerciseQuestion) practice.ExerciseQuestion {
	var locCopy *music.FretLocation
	if q.TargetLocation != nil {
		l := *q.TargetLocation
		locCopy = &l
	}
	return practice.ExerciseQuestion{
		Index:             q.Index,
		Category:          q.Category,
		PromptText:        q.PromptText,
		TargetLocation:    locCopy,
		TargetPitchLabel:  q.TargetPitchLabel,
		TargetDegreeLabel: q.TargetDegreeLabel,
		StringRange:       q.StringRange,
		FretRange:         q.FretRange,
	}
}

func orderedHighToLow(tuning music.Tuning) []music.StringSpec {
	out := slices.Clone(tuning.Strings)
	slices.SortFunc(out, func(a, b music.StringSpec) int {
		return a.Number - b.Number
	})
	return out
}

// SubmitExerciseAnswer evaluates a learner's answer against server-side state and persists the attempt.
func (uc *UseCases) SubmitExerciseAnswer(ctx context.Context, input SubmitAnswerInput) (AnswerFeedbackOutput, error) {
	if input.SessionID == "" {
		return AnswerFeedbackOutput{}, fmt.Errorf("%w: sessionId is required", domain.ErrInvalidInput)
	}

	uc.mu.Lock()
	state, ok := uc.active[input.SessionID]
	if !ok {
		uc.mu.Unlock()
		return AnswerFeedbackOutput{}, uc.classifyMissingSession(ctx, input.SessionID)
	}
	if input.QuestionIndex < 0 || input.QuestionIndex >= len(state.questions) {
		uc.mu.Unlock()
		return AnswerFeedbackOutput{}, fmt.Errorf("%w: questionIndex %d out of range", domain.ErrInvalidInput, input.QuestionIndex)
	}
	if state.answered[input.QuestionIndex] {
		uc.mu.Unlock()
		return AnswerFeedbackOutput{}, fmt.Errorf("%w: question %d has already been answered", domain.ErrInvalidInput, input.QuestionIndex)
	}
	question := state.questions[input.QuestionIndex]
	tuning := state.tuning
	strict := state.strictSpelling
	uc.mu.Unlock()

	submitted, err := parseSubmittedAnswer(question.Category, input)
	if err != nil {
		return AnswerFeedbackOutput{}, err
	}

	result, err := practice.EvaluateAnswer(question, submitted, tuning, strict)
	if err != nil {
		return AnswerFeedbackOutput{}, err
	}

	if err := uc.persistEvaluatedAttempt(ctx, input, question, submitted, result); err != nil {
		return AnswerFeedbackOutput{}, err
	}

	uc.mu.Lock()
	state, ok = uc.active[input.SessionID]
	if !ok {
		uc.mu.Unlock()
		return AnswerFeedbackOutput{}, domain.ErrSessionClosed
	}
	state.answered[input.QuestionIndex] = true
	if result.IsCorrect {
		state.correctCount++
	}
	totalAnswered := len(state.answered)
	correctCount := state.correctCount
	uc.mu.Unlock()

	return AnswerFeedbackOutput{
		Result:        result,
		TotalAnswered: totalAnswered,
		CorrectCount:  correctCount,
	}, nil
}

func (uc *UseCases) persistEvaluatedAttempt(
	ctx context.Context,
	input SubmitAnswerInput,
	question practice.ExerciseQuestion,
	submitted practice.ExerciseAnswer,
	result practice.EvaluationResult,
) error {
	promptJSON, err := json.Marshal(sanitizeQuestion(question))
	if err != nil {
		return fmt.Errorf("marshal prompt: %w", err)
	}
	expectedJSON, err := json.Marshal(result.Expected)
	if err != nil {
		return fmt.Errorf("marshal expected answer: %w", err)
	}
	submittedJSON, err := json.Marshal(submitted)
	if err != nil {
		return fmt.Errorf("marshal submitted answer: %w", err)
	}

	return uc.repo.RecordAttempt(ctx, practice.ExerciseAttempt{
		SessionID:      input.SessionID,
		QuestionIndex:  input.QuestionIndex,
		Category:       question.Category,
		PromptJSON:     string(promptJSON),
		ExpectedJSON:   string(expectedJSON),
		SubmittedJSON:  string(submittedJSON),
		IsCorrect:      result.IsCorrect,
		ResponseTimeMs: max(0, input.ResponseTimeMs),
		AnsweredAt:     uc.now().UTC(),
	})
}

func parseSubmittedAnswer(cat practice.ExerciseCategory, input SubmitAnswerInput) (practice.ExerciseAnswer, error) {
	if cat == practice.CategoryNoteID {
		note, err := music.ParseSpelledNote(input.SpelledNote)
		if err != nil {
			return practice.ExerciseAnswer{}, err
		}
		return practice.ExerciseAnswer{SpelledNote: &note}, nil
	}

	return practice.ExerciseAnswer{Locations: slices.Clone(input.Locations)}, nil
}

// CompleteSession finalizes an active session as completed and removes it from memory.
func (uc *UseCases) CompleteSession(ctx context.Context, sessionID string) (practice.PracticeSession, error) {
	return uc.finalizeSession(ctx, sessionID, practice.StatusCompleted)
}

// AbandonSession finalizes an active session as abandoned and removes it from memory.
func (uc *UseCases) AbandonSession(ctx context.Context, sessionID string) (practice.PracticeSession, error) {
	return uc.finalizeSession(ctx, sessionID, practice.StatusAbandoned)
}

func (uc *UseCases) finalizeSession(ctx context.Context, sessionID string, status practice.SessionStatus) (practice.PracticeSession, error) {
	if sessionID == "" {
		return practice.PracticeSession{}, fmt.Errorf("%w: sessionId is required", domain.ErrInvalidInput)
	}

	now := uc.now().UTC()
	uc.mu.Lock()
	state, ok := uc.active[sessionID]
	var startedAt time.Time
	if ok {
		startedAt = state.session.StartedAt
	}
	uc.mu.Unlock()

	if !ok {
		sess, err := uc.repo.GetSession(ctx, sessionID)
		if err != nil {
			return practice.PracticeSession{}, err
		}
		if sess.Status != practice.StatusInProgress {
			return practice.PracticeSession{}, fmt.Errorf("%w: %s", domain.ErrSessionClosed, sessionID)
		}
		startedAt = sess.StartedAt
	}

	durationSec := max(0, int(now.Sub(startedAt).Seconds()))
	finalized, err := uc.repo.FinalizeSession(ctx, sessionID, status, now, durationSec)
	if err != nil {
		return practice.PracticeSession{}, err
	}

	uc.mu.Lock()
	delete(uc.active, sessionID)
	uc.mu.Unlock()

	return finalized, nil
}

func (uc *UseCases) classifyMissingSession(ctx context.Context, sessionID string) error {
	sess, err := uc.repo.GetSession(ctx, sessionID)
	if err != nil {
		return err
	}
	if sess.Status != practice.StatusInProgress {
		return fmt.Errorf("%w: %s", domain.ErrSessionClosed, sessionID)
	}
	return fmt.Errorf("%w: session %s is no longer active in memory", domain.ErrSessionClosed, sessionID)
}

func (uc *UseCases) resolveScaleAndInstrument(ctx context.Context, scaleID, rootKey string) (music.ScaleInstance, music.InstrumentConfig, domainsettings.AppSettings, error) {
	root, err := music.ParseSpelledNote(rootKey)
	if err != nil {
		return music.ScaleInstance{}, music.InstrumentConfig{}, domainsettings.AppSettings{}, err
	}
	inst, err := uc.catalog.InstantiateScale(scaleID, root)
	if err != nil {
		return music.ScaleInstance{}, music.InstrumentConfig{}, domainsettings.AppSettings{}, err
	}
	cfg, err := uc.settings.GetSettings(ctx)
	if err != nil {
		return music.ScaleInstance{}, music.InstrumentConfig{}, domainsettings.AppSettings{}, fmt.Errorf("load settings: %w", err)
	}
	tuning, err := uc.catalog.GetTuning(cfg.Fretboard.TuningID)
	if err != nil {
		return music.ScaleInstance{}, music.InstrumentConfig{}, domainsettings.AppSettings{}, err
	}
	return inst, music.InstrumentConfig{Tuning: tuning, FretCount: cfg.Fretboard.FretCount}, cfg, nil
}

func (uc *UseCases) resolveStrategy(def music.ScaleDefinition, tuning music.Tuning, requestedID string) (music.PositionStrategy, bool, string, error) {
	if requestedID != "" {
		s, err := uc.catalog.GetStrategy(requestedID)
		if err != nil {
			return nil, false, "", err
		}
		if !s.Supports(def, tuning) {
			return nil, false, "", fmt.Errorf("%w: %s does not support %s in %s tuning", domain.ErrIncompatibleStrategy, requestedID, def.ID, tuning.ID)
		}
		return s, true, "", nil
	}

	avail, err := uc.catalog.ListTeachingSystemsForTuning(def.ID, tuning)
	if err != nil {
		return nil, false, "", err
	}
	for _, item := range avail {
		if !item.Compatible {
			continue
		}
		s, getErr := uc.catalog.GetStrategy(item.System.ID)
		if getErr != nil {
			return nil, false, "", getErr
		}
		return s, true, "", nil
	}

	return nil, false, fmt.Sprintf("No position system supports %s in %s tuning. Open this scale in Scale Explorer for Full Fretboard View.", def.Name, tuning.Name), nil
}
