package config

import (
	"fmt"
	"os"
)

type DatabaseConfig struct {
	Dsn string
}

func LoadDatabaseConfig() DatabaseConfig {
	return DatabaseConfig{
		Dsn: fmt.Sprintf(
			"host=%s user=%s password=%s dbname=%s port=%s sslmode=%s TimeZone=%s",
			os.Getenv("DB_HOST"),
			os.Getenv("DB_USER"),
			os.Getenv("DB_PASSWORD"),
			os.Getenv("DB_NAME"),
			os.Getenv("DB_PORT"),
			os.Getenv("DB_SSLMODE"),
			os.Getenv("DB_TIMEZONE"),
		),
	}
}
