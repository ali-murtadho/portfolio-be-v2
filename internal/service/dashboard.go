package service

import (
	"context"

	"github.com/portfolio/portfolio-api/internal/domain"
	"github.com/portfolio/portfolio-api/internal/repository"
)

// DashboardService assembles the admin dashboard summary from the underlying
// content counts and recent Messages (Req 15).
type DashboardService struct {
	dashboard *repository.DashboardRepository
}

// NewDashboardService constructs a DashboardService.
func NewDashboardService(dashboard *repository.DashboardRepository) *DashboardService {
	return &DashboardService{dashboard: dashboard}
}

// Summary returns the dashboard summary containing total content counts, the
// unread-message count, and the 5 most recent Messages (Req 15.1, 15.2, 15.3).
func (s *DashboardService) Summary(ctx context.Context) (domain.DashboardSummary, error) {
	counts, err := s.dashboard.Counts(ctx)
	if err != nil {
		return domain.DashboardSummary{}, err
	}

	unread, err := s.dashboard.UnreadMessageCount(ctx)
	if err != nil {
		return domain.DashboardSummary{}, err
	}

	recent, err := s.dashboard.RecentMessages(ctx)
	if err != nil {
		return domain.DashboardSummary{}, err
	}

	return domain.DashboardSummary{
		Counts:         counts,
		UnreadMessages: unread,
		RecentMessages: recent,
	}, nil
}
