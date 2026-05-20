package config

import (
	"fmt"
	"os"
	"strconv"
)

type Config struct {
	DBHost        string
	DBPort        int
	DBName        string
	DBUser        string
	DBPassword    string
	DBPoolMin     int
	DBPoolMax     int
	LogLevel      string
	FrontendOrigin string
	Port          int
}

func Load() (*Config, error) {
	cfg := &Config{
		DBHost:         getEnv("DB_HOST", "localhost"),
		DBName:         getEnv("DB_NAME", "atomic_inventory"),
		DBUser:         getEnv("DB_USER", "atomic_user"),
		DBPassword:     getEnv("DB_PASSWORD", ""),
		LogLevel:       getEnv("LOG_LEVEL", "info"),
		FrontendOrigin: getEnv("FRONTEND_ORIGIN", "http://localhost:3000"),
	}

	var err error
	if cfg.DBPort, err = getEnvInt("DB_PORT", 5432); err != nil {
		return nil, fmt.Errorf("DB_PORT: %w", err)
	}
	if cfg.DBPoolMin, err = getEnvInt("DB_POOL_MIN", 5); err != nil {
		return nil, fmt.Errorf("DB_POOL_MIN: %w", err)
	}
	if cfg.DBPoolMax, err = getEnvInt("DB_POOL_MAX", 25); err != nil {
		return nil, fmt.Errorf("DB_POOL_MAX: %w", err)
	}
	if cfg.Port, err = getEnvInt("PORT", 8080); err != nil {
		return nil, fmt.Errorf("PORT: %w", err)
	}

	if cfg.DBPassword == "" {
		return nil, fmt.Errorf("DB_PASSWORD is required")
	}

	return cfg, nil
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func getEnvInt(key string, fallback int) (int, error) {
	v := os.Getenv(key)
	if v == "" {
		return fallback, nil
	}
	n, err := strconv.Atoi(v)
	if err != nil {
		return 0, fmt.Errorf("invalid integer %q", v)
	}
	return n, nil
}
