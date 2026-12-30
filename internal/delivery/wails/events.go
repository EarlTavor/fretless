package wails

import (
	"sync"

	settingsapp "fretless/internal/application/settings"
	domainsettings "fretless/internal/domain/settings"

	"github.com/wailsapp/wails/v3/pkg/application"
)

// EventSettingsUpdated is emitted whenever persisted application settings change.
const EventSettingsUpdated = "settings:updated"

var (
	registerEventsOnce sync.Once
	_                  settingsapp.EventEmitter = (*EventEmitter)(nil)
)

// RegisterEvents registers typed custom Wails v3 events exactly once.
func RegisterEvents() {
	registerEventsOnce.Do(func() {
		application.RegisterEvent[AppSettingsDTO](EventSettingsUpdated)
	})
}

// EventEmitter adapts application event notifications to Wails v3 app events.
type EventEmitter struct {
	mu  sync.RWMutex
	app *application.App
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

// EmitSettingsUpdated broadcasts the updated settings DTO to subscribed UI listeners.
func (e *EventEmitter) EmitSettingsUpdated(next domainsettings.AppSettings) {
	e.mu.RLock()
	app := e.app
	e.mu.RUnlock()

	if app == nil || app.Event == nil {
		return
	}
	app.Event.Emit(EventSettingsUpdated, toAppSettingsDTO(next))
}
