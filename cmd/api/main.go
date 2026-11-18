package main

import (
	"log"

	"go-be-clean/cmd/server"
	"go-be-clean/pkg/config"
	"go-be-clean/pkg/database"
)

func main() {
	cfg, err := config.LoadConfig()
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	if err := database.RunMigrations(cfg.DatabaseURL); err != nil {
		log.Fatalf("Failed to run migrations: %v", err)
	}

	dbPool, err := database.NewPostgresPool(cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	log.Println("Database connected successfully!")

	srv := server.NewServer(cfg, dbPool)

	go srv.Start()

	srv.WaitForShutdown()
}
