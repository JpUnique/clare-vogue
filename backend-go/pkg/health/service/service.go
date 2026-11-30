package service

import (
	"context"
	"time"

	"github.com/jpunique/clare-vogue/backend/pkg/health/model"
	"github.com/jpunique/clare-vogue/backend/pkg/health/repository"
)

type Service struct {
	repo repository.Repository
}

func New(repo repository.Repository) *Service {
	return &Service{repo: repo}
}

// CheckDependencies pings every backing store with a 5 second budget.
func (s *Service) CheckDependencies(ctx context.Context) map[string]model.DependencyCheck {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	start := time.Now()
	if err := s.repo.PingDatabase(ctx); err != nil {
		return map[string]model.DependencyCheck{"database": {Ready: false, Error: err.Error()}}
	}
	latency := time.Since(start).Milliseconds()
	return map[string]model.DependencyCheck{"database": {Ready: true, Latency: &latency}}
}
