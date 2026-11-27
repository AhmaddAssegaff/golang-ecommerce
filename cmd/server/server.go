package server

import (
	"errors"
	"log"
	"net"
	"os"
	"os/signal"
	"time"

	"github.com/AhmaddAssegaff/golang-ecommerce.git/pkg/config"
	"github.com/AhmaddAssegaff/golang-ecommerce.git/pkg/constants"

	"github.com/gofiber/fiber/v3"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Server struct {
	App *fiber.App
	DB  *pgxpool.Pool
	Cfg *config.Config
}

func NewServer(cfg *config.Config, db *pgxpool.Pool) *Server {
	app := fiber.New(fiber.Config{
		IdleTimeout: constants.ServerIdleTimeout,
	})

	server := &Server{
		App: app,
		DB:  db,
		Cfg: cfg,
	}

	server.SetupMiddlewares()
	server.SetupRoutes()

	return server
}

func (s *Server) Start() {
	address := ":" + s.Cfg.AppPort
	log.Printf("Server starting on http://localhost%s", address)

	if err := s.App.Listen(address); err != nil && !errors.Is(err, net.ErrClosed) {
		log.Panicf("Fiber server crashed: %v", err)
	}
}

func (s *Server) WaitForShutdown() {
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt)
	<-quit

	log.Println("Interrupt signal received, shutting down gracefully...")

	if err := s.App.ShutdownWithTimeout(5 * time.Second); err != nil {
		log.Printf("Server shutdown error: %v\n", err)
	}

	if s.DB != nil {
		s.DB.Close()
		log.Println("Database connection pool closed safely.")
	}

	log.Println("Server exited cleanly.")
}
