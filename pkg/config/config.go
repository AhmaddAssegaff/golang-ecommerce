package config

import (
	"github.com/joho/godotenv"
	"os"
)

type Config struct {
	AppPort          string
	DatabaseURL      string
	DatabaseUser     string
	DatabasePassword string
	DatabaseHost     string
	DatabasePort     string
	DatabaseName     string
	DatabaseSSLMode  string
}

func getEnv(key string, fallback string) string {
	if value, exists := os.LookupEnv(key); exists && value != "" {
		return value
	}
	return fallback
}

func LoadConfig() (*Config, error) {
	_ = godotenv.Load()

	return &Config{
		AppPort:          getEnv("APP_PORT", ""),
		DatabaseURL:      getEnv("DATABASE_URL", ""),
		DatabaseUser:     getEnv("DATABASE_USER", "postgres"),
		DatabasePassword: getEnv("DATABASE_PASSWORD", ""),
		DatabaseHost:     getEnv("DATABASE_HOST", "localhost"),
		DatabasePort:     getEnv("DATABASE_PORT", "5432"),
		DatabaseName:     getEnv("DATABASE_NAME", "dbname"),
		DatabaseSSLMode:  getEnv("DATABASE_SSLMODE", "disable"),
	}, nil
}
