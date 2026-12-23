package infra

import (
	"errors"
	"fmt"
	"os"
	"time"

	"github.com/joho/godotenv"
)

type Config struct {
	Port                                                               string
	DBHost, DBPort, DBUser, DBPassword, DBName, FrontendURL, JWTSecret string
	AccessTTL, RefreshTTL                                              time.Duration
}

func getenv(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}

func LoadConfig() (Config, error) {
	if err := godotenv.Load(); err != nil && !errors.Is(err, os.ErrNotExist) {
		return Config{}, fmt.Errorf("load environment configuration: %w", err)
	}

	c := Config{
		Port:        getenv("PORT", "8080"),
		DBHost:      getenv("DB_HOST", "localhost"),
		DBPort:      getenv("DB_PORT", "5432"),
		DBUser:      getenv("DB_USER", "postgres"),
		DBPassword:  getenv("DB_PASSWORD", "postgres"),
		DBName:      getenv("DB_NAME", "university_system"),
		FrontendURL: getenv("FRONTEND_URL", "http://localhost:5173"),
		JWTSecret:   getenv("JWT_SECRET", "development-only-change-me"),
	}
	var err error
	c.AccessTTL, err = time.ParseDuration(getenv("JWT_ACCESS_TTL", "15m"))
	if err != nil {
		return Config{}, fmt.Errorf("invalid JWT_ACCESS_TTL: %w", err)
	}
	c.RefreshTTL, err = time.ParseDuration(getenv("JWT_REFRESH_TTL", "72h"))
	if err != nil {
		return Config{}, fmt.Errorf("invalid JWT_REFRESH_TTL: %w", err)
	}
	return c, nil
}
