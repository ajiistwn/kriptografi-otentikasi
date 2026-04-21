package config

import (
	"os"
	"strconv"
)

type JWTConfig struct {
	SecretKey       string
	TokenDuration  int // in minutes
	RefreshDuration int // in minutes
}

func LoadJWTConfig() JWTConfig {
	secretKey := os.Getenv("JWT_SECRET_KEY")
	tokenDurationStr := os.Getenv("JWT_TOKEN_DURATION")
	refreshDurationStr := os.Getenv("JWT_REFRESH_DURATION")

	tokenDuration, err := strconv.Atoi(tokenDurationStr)
	if err != nil {
		tokenDuration = 15 // default 15 minutes
	}

	refreshDuration, err := strconv.Atoi(refreshDurationStr)
	if err != nil {
		refreshDuration = 60 * 24 * 7 // default 7 days
	}

	return JWTConfig{
		SecretKey:       secretKey,
		TokenDuration:  tokenDuration,
		RefreshDuration: refreshDuration,
	}
}