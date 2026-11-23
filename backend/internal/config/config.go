package config

import (
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/joho/godotenv"
)

type Config struct {
	DatabaseURL    string
	Port           string
	TrustedOrigins []string
}

func Load() (*Config, error) {
	if err := godotenv.Load(); err != nil && errors.Is(err, os.ErrNotExist) {
		return &Config{}, fmt.Errorf("load .env: %w", err)
	}

	databaseURL := strings.TrimSpace(os.Getenv("DATABASE_URL"))
	if databaseURL == "" {
		return &Config{}, fmt.Errorf("DATABASE_URL is required")
	}

	port := strings.TrimSpace(os.Getenv("PORT"))
	if port == "" {
		port = "8080"
	}

	portNum, err := strconv.Atoi(port)
	if err != nil || portNum < 1 || portNum > 65535 {
		return &Config{}, fmt.Errorf("invalid PORT: %q", port)
	}

	corsTrustedOrigins := strings.Fields(os.Getenv("CORS_TRUSTED_ORIGINS"))

	return &Config{
		DatabaseURL:    databaseURL,
		Port:           port,
		TrustedOrigins: corsTrustedOrigins,
	}, nil
}
