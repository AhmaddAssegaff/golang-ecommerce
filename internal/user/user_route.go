package user

import "github.com/gofiber/fiber/v3"

type userRoute interface {
	Register(router fiber.Router)
}

type UserRoute struct {
	userHandler *UserHandler
}

func NewUserRoute(userHandler *UserHandler) *UserRoute {
	return &UserRoute{
		userHandler: userHandler,
	}
}

func (r *UserRoute) Register(router fiber.Router) {
	users := router.Group("/users")

	// users.Get("/", r.userHandler.List)
	// users.Post("/", r.userHandler.Create)
	// users.Get("/:id", r.userHandler.GetByID)
	// users.Patch("/:id", r.userHandler.Update)
	// users.Delete("/:id", r.userHandler.Delete)
}
