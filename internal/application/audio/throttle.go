package audio

import (
	"math"
	"slices"
	"time"
)

const (
	defaultMinEmitInterval = 40 * time.Millisecond // 25 Hz (strictly <= 30 Hz)
	centsDedupEpsilon      = 1.5
	scoreDedupEpsilon      = 0.05
)

// EventThrottler caps high-frequency level and pitch event emission to <= 25 Hz
// and suppresses insignificant sustained updates.
type EventThrottler struct {
	minInterval   time.Duration
	lastLevelEmit time.Time
	lastPitchEmit time.Time
	hasLastPitch  bool
	lastPitch     DetectedNote
}

// NewEventThrottler constructs an EventThrottler enforcing a minimum interval between events.
func NewEventThrottler(minInterval time.Duration) *EventThrottler {
	if minInterval <= 0 {
		minInterval = defaultMinEmitInterval
	}

	return &EventThrottler{minInterval: minInterval}
}

// Reset clears emission history for a fresh capture session.
func (t *EventThrottler) Reset() {
	t.lastLevelEmit = time.Time{}
	t.lastPitchEmit = time.Time{}
	t.hasLastPitch = false
	t.lastPitch = DetectedNote{}
}

// ShouldEmitLevel reports whether a level event should be emitted at now.
func (t *EventThrottler) ShouldEmitLevel(now time.Time, force bool) bool {
	if force || t.lastLevelEmit.IsZero() || now.Sub(t.lastLevelEmit) >= t.minInterval {
		t.lastLevelEmit = now
		return true
	}

	return false
}

// ShouldEmitPitch reports whether note should be emitted at now.
// Lock transitions, MIDI changes, clear events, and scale-membership changes bypass throttling.
func (t *EventThrottler) ShouldEmitPitch(now time.Time, note DetectedNote) bool {
	if !t.hasLastPitch {
		if !note.Active {
			return false
		}
		t.recordPitch(now, note)
		return true
	}

	if note.Active != t.lastPitch.Active {
		t.recordPitch(now, note)
		return true
	}
	if !note.Active {
		return false
	}

	if pitchContextChanged(t.lastPitch, note) {
		t.recordPitch(now, note)
		return true
	}

	if now.Sub(t.lastPitchEmit) < t.minInterval {
		return false
	}

	if math.Abs(note.Pitch.Cents-t.lastPitch.Pitch.Cents) < centsDedupEpsilon &&
		math.Abs(note.Pitch.Confidence-t.lastPitch.Pitch.Confidence) < scoreDedupEpsilon &&
		math.Abs(note.Pitch.Stability-t.lastPitch.Pitch.Stability) < scoreDedupEpsilon {
		return false
	}

	t.recordPitch(now, note)
	return true
}

func (t *EventThrottler) recordPitch(now time.Time, note DetectedNote) {
	note.CandidateLocations = slices.Clone(note.CandidateLocations)
	t.lastPitchEmit = now
	t.hasLastPitch = true
	t.lastPitch = note
}

func pitchContextChanged(prev, next DetectedNote) bool {
	if prev.Pitch.NearestMIDI != next.Pitch.NearestMIDI ||
		prev.ScaleActive != next.ScaleActive ||
		prev.InSelectedScale != next.InSelectedScale ||
		prev.NoteLabel != next.NoteLabel ||
		prev.Octave != next.Octave ||
		!slices.Equal(prev.CandidateLocations, next.CandidateLocations) {
		return true
	}
	prevDeg := ""
	if prev.MatchedDegree != nil {
		prevDeg = prev.MatchedDegree.Label
	}
	nextDeg := ""
	if next.MatchedDegree != nil {
		nextDeg = next.MatchedDegree.Label
	}

	return prevDeg != nextDeg
}
