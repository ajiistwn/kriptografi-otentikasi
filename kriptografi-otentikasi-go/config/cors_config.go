package config

import (
	"os"

	"github.com/joho/godotenv"
)

type CORSConfig struct {
	AllowOrigins     string
	AllowMethods     string
	AllowHeaders     string
	AllowCredentials bool
}

func LoadCORSConfig() CORSConfig {
	_ = godotenv.Load()

	return CORSConfig{
		AllowOrigins:     os.Getenv("CORS_ALLOW_ORIGINS"),
		AllowMethods:     os.Getenv("CORS_ALLOW_METHODS"),
		AllowHeaders:     os.Getenv("CORS_ALLOW_HEADERS"),
		AllowCredentials: os.Getenv("CORS_ALLOW_CREDENTIALS") == "true",
	}
}