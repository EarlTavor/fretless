// Package domain defines shared sentinel errors and pure business invariants.
package domain

import "errors"

var (
	// ErrInvalidInput indicates caller input failed domain validation.
	ErrInvalidInput = errors.New("invalid input")
	// ErrNotFound indicates a requested resource does not exist.
	ErrNotFound = errors.New("not found")
	// ErrIncompatibleStrategy indicates a position strategy does not support a scale or tuning.
	ErrIncompatibleStrategy = errors.New("incompatible position strategy")
	// ErrAudioUnavailable indicates native audio capture hardware is unavailable.
	ErrAudioUnavailable = errors.New("audio unavailable")
	// ErrSessionClosed indicates a practice session has already been completed or abandoned.
	ErrSessionClosed = errors.New("practice session is already closed")
)
