package config

import (
	"fmt"
	"os"
	"strconv"
	"time"

	"github.com/joho/godotenv"
)

type Config struct {
	HTTPAddr        string
	DatabaseURL     string
	BcryptCost      int
	DefaultLimit    int32
	MaxLimit        int32
	JWTSecret       string
	JWTAccessTTL    time.Duration
	JWTRefreshTTL   time.Duration
	JWTIssuer       string
}

func Load() (*Config, error) {
	_ = godotenv.Load()

	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		return nil, fmt.Errorf("DATABASE_URL is required")
	}

	addr := os.Getenv("HTTP_ADDR")
	if addr == "" {
		addr = ":8080"
	}

	cost := 10
	if v := os.Getenv("BCRYPT_COST"); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil {
			return nil, fmt.Errorf("invalid BCRYPT_COST: %w", err)
		}
		cost = n
	}

	secret := os.Getenv("JWT_SECRET")
	if secret == "" {
		return nil, fmt.Errorf("JWT_SECRET is required")
	}

	accessTTL := 15 * time.Minute
	if v := os.Getenv("JWT_ACCESS_TTL"); v != "" {
		d, err := time.ParseDuration(v)
		if err != nil {
			return nil, fmt.Errorf("invalid JWT_ACCESS_TTL: %w", err)
		}
		accessTTL = d
	}

	refreshTTL := 7 * 24 * time.Hour
	if v := os.Getenv("JWT_REFRESH_TTL"); v != "" {
		d, err := time.ParseDuration(v)
		if err != nil {
			return nil, fmt.Errorf("invalid JWT_REFRESH_TTL: %w", err)
		}
		refreshTTL = d
	}

	issuer := os.Getenv("JWT_ISSUER")
	if issuer == "" {
		issuer = "huser"
	}

	return &Config{
		HTTPAddr:      addr,
		DatabaseURL:   dsn,
		BcryptCost:    cost,
		DefaultLimit:  20,
		MaxLimit:      100,
		JWTSecret:     secret,
		JWTAccessTTL:  accessTTL,
		JWTRefreshTTL: refreshTTL,
		JWTIssuer:     issuer,
	}, nil
}
