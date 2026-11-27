package server

import "github.com/AhmaddAssegaff/golang-ecommerce.git/internal/health"

func (s *Server) SetupRoutes() {
	api := s.App.Group("/api")

	healthDeps := health.NewHealthDeps(s.DB)
	healthDeps.Handler.RegisterRoutes(api)

	// Nanti untuk modul user:
	// userContainer := user.NewUserContainer(s.DB)
	// userContainer.Handler.RegisterRoutes(api)
}
