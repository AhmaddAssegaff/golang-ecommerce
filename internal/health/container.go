package health

import (
	"github.com/jackc/pgx/v5/pgxpool"
)

type HealthDeps struct {
	Handler    *HealthHandler
	repository *HealthRepository
	service    *HealthService
}

func NewHealthDeps(db *pgxpool.Pool) *HealthDeps {
	repo := NewHealthRepository(db)
	svc := NewHealthService(repo)
	handler := NewHealthHandler(svc)

	return &HealthDeps{
		Handler:    handler,
		repository: &repo,
		service:    &svc,
	}
}
