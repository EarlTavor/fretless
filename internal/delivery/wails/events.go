package wails

import (
	"sync"

	audioapp "fretless/internal/application/audio"
	settingsapp "fretless/internal/application/settings"
	domainaudio "fretless/internal/domain/audio"
	domainsettings "fretless/internal/domain/settings"

	"github.com/wailsapp/wails/v3/pkg/application"
)

// Typed custom Wails v3 event names.
const (
	EventSettingsUpdated = "settings:updated"
	EventAudioPitch      = "audio:pitch"
	EventAudioLevel      = "audio:level"
	EventAudioStatus     = "audio:status"
)

var (
	registerEventsOnce sync.Once
	_                  settingsapp.EventEmitter = (*EventEmitter)(nil)
	_                  audioapp.EventEmitter    = (*EventEmitter)(nil)
)

// RegisterEvents registers typed custom Wails v3 events exactly once.
func RegisterEvents() {
	registerEventsOnce.Do(func() {
		application.RegisterEvent[AppSettingsDTO](EventSettingsUpdated)
		application.RegisterEvent[PitchDetectedEventDTO](EventAudioPitch)
		application.RegisterEvent[AudioLevelEventDTO](EventAudioLevel)
		application.RegisterEvent[AudioStatusEventDTO](EventAudioStatus)
	})
}

// EventEmitter adapts application event notifications to Wails v3 app events.
type EventEmitter struct {
	mu               sync.RWMutex
	app              *application.App
	settingsObserver func(domainsettings.AppSettings)
}

// NewEventEmitter constructs an EventEmitter ready to attach to a Wails App.
func NewEventEmitter() *EventEmitter {
	return &EventEmitter{}
}

// AttachApp binds the initialized Wails application instance to this emitter.
func (e *EventEmitter) AttachApp(app *application.App) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.app = app
}

// SetSettingsObserver registers an internal callback invoked whenever settings update.
func (e *EventEmitter) SetSettingsObserver(fn func(domainsettings.AppSettings)) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.settingsObserver = fn
}

// EmitSettingsUpdated broadcasts the updated settings DTO and notifies any registered backend observer.
func (e *EventEmitter) EmitSettingsUpdated(next domainsettings.AppSettings) {
	e.mu.RLock()
	app := e.app
	observer := e.settingsObserver
	e.mu.RUnlock()

	if observer != nil {
		observer(next)
	}
	if app == nil || app.Event == nil {
		return
	}
	app.Event.Emit(EventSettingsUpdated, toAppSettingsDTO(next))
}

// EmitPitch broadcasts a throttled pitch detection event to subscribed UI listeners.
func (e *EventEmitter) EmitPitch(note audioapp.DetectedNote) {
	e.mu.RLock()
	app := e.app
	e.mu.RUnlock()

	if app == nil || app.Event == nil {
		return
	}
	app.Event.Emit(EventAudioPitch, toPitchDetectedEventDTO(note))
}

// EmitLevel broadcasts a throttled audio input level event to subscribed UI listeners.
func (e *EventEmitter) EmitLevel(level domainaudio.AudioLevel) {
	e.mu.RLock()
	app := e.app
	e.mu.RUnlock()

	if app == nil || app.Event == nil {
		return
	}
	app.Event.Emit(EventAudioLevel, toAudioLevelEventDTO(level))
}

// EmitStatus broadcasts an audio capture status transition event to subscribed UI listeners.
func (e *EventEmitter) EmitStatus(status audioapp.DetectionStatus) {
	e.mu.RLock()
	app := e.app
	e.mu.RUnlock()

	if app == nil || app.Event == nil {
		return
	}
	app.Event.Emit(EventAudioStatus, toDetectionStatusDTO(status))
}
