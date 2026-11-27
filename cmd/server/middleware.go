package server

import (
	"github.com/AhmaddAssegaff/golang-ecommerce.git/pkg/constants"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/limiter"
	"github.com/gofiber/fiber/v3/middleware/logger"
	"github.com/gofiber/fiber/v3/middleware/recover"
)

func (s *Server) SetupMiddlewares() {
	s.App.Use(recover.New())

	s.App.Use(logger.New(logger.Config{
		Format: "[${time}] ${status} - ${latency} ${method} ${path}\n",
	}))

	s.App.Use(limiter.New(limiter.Config{
		Max:        constants.MaxRequestsPerMinute,
		Expiration: constants.RateLimitExpiration,
		KeyGenerator: func(c fiber.Ctx) string {
			return c.IP()
		},
		LimitReached: func(c fiber.Ctx) error {
			return c.Status(fiber.StatusTooManyRequests).JSON(fiber.Map{
				"status":  "error",
				"message": "Too many requests. Please try again later.",
			})
		},
	}))
}
