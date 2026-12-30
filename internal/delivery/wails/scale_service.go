package wails

import (
	"context"
	"fretless/internal/domain/music"

	scaleapp "fretless/internal/application/scale"
)

// ScaleService exposes scale catalog, fretboard projection, and study history RPC methods over Wails v3 IPC.
type ScaleService struct {
	useCases *scaleapp.UseCases
}

// NewScaleService constructs a ScaleService with explicit scale use cases.
func NewScaleService(useCases *scaleapp.UseCases) *ScaleService {
	return &ScaleService{useCases: useCases}
}

// ListScales returns all supported scale catalog entries.
func (s *ScaleService) ListScales() []ScaleSummaryDTO {
	scales := s.useCases.ListScales()
	out := make([]ScaleSummaryDTO, len(scales))
	for i, def := range scales {
		out[i] = toScaleSummaryDTO(def)
	}

	return out
}

// ListRootKeys returns the 12 canonical chromatic root keys.
func (s *ScaleService) ListRootKeys() []RootKeyDTO {
	keys := s.useCases.ListRootKeys()
	out := make([]RootKeyDTO, len(keys))
	for i, key := range keys {
		out[i] = toRootKeyDTO(key)
	}

	return out
}

// ListTeachingSystems returns teaching systems matching scaleID annotated with active tuning compatibility.
func (s *ScaleService) ListTeachingSystems(scaleID string) ([]TeachingSystemDTO, error) {
	items, err := s.useCases.ListTeachingSystems(context.Background(), scaleID)
	if err != nil {
		return nil, translateError(err)
	}

	out := make([]TeachingSystemDTO, len(items))
	for i, item := range items {
		out[i] = toTeachingSystemDTO(item)
	}

	return out, nil
}

// GetFretboardProjection computes a view-ready fretboard projection without writing study history.
func (s *ScaleService) GetFretboardProjection(req FretboardProjectionRequestDTO) (FretboardProjectionDTO, error) {
	out, err := s.useCases.ProjectFretboard(context.Background(), scaleapp.ProjectionQuery{
		ScaleID:          req.ScaleID,
		RootKey:          req.RootKey,
		TeachingSystemID: req.TeachingSystemID,
		ViewMode:         music.ViewMode(req.ViewMode),
		LabelMode:        music.LabelMode(req.LabelMode),
		ActivePosition:   req.ActivePosition,
	})
	if err != nil {
		return FretboardProjectionDTO{}, translateError(err)
	}

	return toFretboardProjectionDTO(out), nil
}

// RecordScaleStudy persists the last studied timestamp for an explicit scale selection change.
func (s *ScaleService) RecordScaleStudy(req RecordScaleStudyRequestDTO) error {
	err := s.useCases.RecordScaleStudy(
		context.Background(),
		req.ScaleID,
		req.RootKey,
		req.TeachingSystemID,
	)

	return translateError(err)
}
