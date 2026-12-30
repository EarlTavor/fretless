package wails

import (
	"context"

	dashboardapp "fretless/internal/application/dashboard"
)

// DashboardService exposes minimal progress summary reads over Wails v3 IPC.
type DashboardService struct {
	useCases *dashboardapp.UseCases
}

// NewDashboardService constructs a DashboardService with explicit dashboard use cases.
func NewDashboardService(useCases *dashboardapp.UseCases) *DashboardService {
	return &DashboardService{useCases: useCases}
}

// GetSummary returns aggregated completed practice statistics and recent activity.
func (s *DashboardService) GetSummary() (DashboardSummaryDTO, error) {
	out, err := s.useCases.GetSummary(context.Background())
	if err != nil {
		return DashboardSummaryDTO{}, translateError(err)
	}
	return toDashboardSummaryDTO(out), nil
}
