package health

import (
	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/healthcheck"
)

type HealthHandler struct {
	healthService HealthService
}

func NewHealthHandler(healthService HealthService) *HealthHandler {
	return &HealthHandler{
		healthService: healthService,
	}
}

func (h *HealthHandler) RegisterRoutes(router fiber.Router) {
	router.Get(
		healthcheck.LivenessEndpoint,
		healthcheck.New(healthcheck.Config{
			ResponseFormat: healthcheck.FormatJSON,
		}),
	)

	router.Get(
		healthcheck.ReadinessEndpoint,
		healthcheck.New(healthcheck.Config{
			Probe: func(c fiber.Ctx) bool {
				return h.healthService.CheckHealthDb(c.Context()) == nil
			},
			ResponseFormat: healthcheck.FormatJSON,
		}),
	)

	router.Get(
		healthcheck.StartupEndpoint,
		healthcheck.New(healthcheck.Config{
			ResponseFormat: healthcheck.FormatJSON,
		}),
	)
}
