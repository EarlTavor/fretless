package wails

import (
	"context"

	audioapp "fretless/internal/application/audio"
)

// AudioService exposes live audio capture and pitch detection operations over Wails v3 IPC.
type AudioService struct {
	useCases *audioapp.UseCases
}

// NewAudioService constructs an AudioService with explicit audio use cases.
func NewAudioService(useCases *audioapp.UseCases) *AudioService {
	return &AudioService{useCases: useCases}
}

// ListInputDevices returns all OS-visible audio capture devices.
func (s *AudioService) ListInputDevices() ([]AudioInputDeviceDTO, error) {
	devices, err := s.useCases.ListInputDevices()
	if err != nil {
		return nil, translateError(err)
	}

	out := make([]AudioInputDeviceDTO, len(devices))
	for i, dev := range devices {
		out[i] = toAudioInputDeviceDTO(dev)
	}

	return out, nil
}

// StartDetection opens the selected input device and begins monophonic pitch detection.
func (s *AudioService) StartDetection(req StartDetectionRequestDTO) (DetectionStatusDTO, error) {
	st, err := s.useCases.StartDetection(context.Background(), audioapp.StartDetectionRequest{
		DeviceID:     req.DeviceID,
		FallbackName: req.FallbackDeviceName,
		Context:      fromDetectionContextDTO(req.Context),
	})
	if err != nil {
		return toDetectionStatusDTO(st), translateError(err)
	}

	return toDetectionStatusDTO(st), nil
}

// StopDetection stops live capture idempotently.
func (s *AudioService) StopDetection() error {
	return translateError(s.useCases.StopDetection())
}

// UpdateDetectionContext updates scale comparison and string-range filtering without restarting capture.
func (s *AudioService) UpdateDetectionContext(req DetectionContextDTO) error {
	return translateError(s.useCases.UpdateDetectionContext(fromDetectionContextDTO(req)))
}

// GetStatus returns the current audio engine status snapshot.
func (s *AudioService) GetStatus() DetectionStatusDTO {
	return toDetectionStatusDTO(s.useCases.GetStatus())
}

// ServiceShutdown stops audio capture and releases native audio resources during Wails teardown.
func (s *AudioService) ServiceShutdown() error {
	return s.useCases.Shutdown()
}
