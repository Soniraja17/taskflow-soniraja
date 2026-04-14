package config

import (
	"fmt"
	"os"
	"strconv"
)

type Config struct {
	DatabaseURL string
	JWTSecret   string
	Port        string
	BCryptCost  int
}

func Load() (*Config, error) {
	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		return nil, fmt.Errorf("DATABASE_URL is required")
	}
	secret := os.Getenv("JWT_SECRET")
	if secret == "" {
		return nil, fmt.Errorf("JWT_SECRET is required")
	}
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	cost := 12
	if c := os.Getenv("BCRYPT_COST"); c != "" {
		if parsed, err := strconv.Atoi(c); err == nil && parsed >= 10 {
			cost = parsed
		}
	}
	return &Config{
		DatabaseURL: dbURL,
		JWTSecret:   secret,
		Port:        port,
		BCryptCost:  cost,
	}, nil
}
