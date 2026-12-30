package wails

import (
	"errors"
	"fretless/internal/domain"
	"log/slog"
)

func translateError(err error) error {
	if err == nil {
		return nil
	}
	if errors.Is(err, domain.ErrInvalidInput) {
		return errors.New(err.Error())
	}
	if errors.Is(err, domain.ErrNotFound) {
		return errors.New("requested resource was not found")
	}
	if errors.Is(err, domain.ErrIncompatibleStrategy) {
		return errors.New("selected teaching system is incompatible with this scale or tuning")
	}
	if errors.Is(err, domain.ErrSessionClosed) {
		return errors.New("this practice session has already ended")
	}

	slog.Error("unexpected backend error", "error", err)
	return errors.New("an unexpected internal error occurred")
}
