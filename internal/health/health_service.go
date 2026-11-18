package health

import (
	"context"
)

type HealthService interface {
	CheckHealthDb(ctx context.Context) error
}

type healthService struct {
	healthRepo HealthRepository
}

func NewHealthService(healthRepo HealthRepository) HealthService {
	return &healthService{
		healthRepo: healthRepo,
	}
}

func (s *healthService) CheckHealthDb(ctx context.Context) error {
	return s.healthRepo.CheckDB(ctx)
}
