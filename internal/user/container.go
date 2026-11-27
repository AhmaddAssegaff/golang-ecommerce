package user

import (
	"github.com/jackc/pgx/v5/pgxpool"
)

type UserDeps struct {
	UserRoute      *UserRoute
	UserHandler    *UserHandler
	UserService    *UserService
	UserRepository *UserRepository
}

func NewUserDeps(db *pgxpool.Pool) *UserDeps {
	userRepository := NewUserRepository(db)
	userService := NewUserService(userRepository)
	userHandler := NewUserHandler(userService)
	userRoute := NewUserRoute(userHandler)

	return &UserDeps{
		UserRoute:      userRoute,
		UserHandler:    userHandler,
		UserService:    userService,
		UserRepository: userRepository,
	}
}
