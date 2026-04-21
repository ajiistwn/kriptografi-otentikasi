package config

import (
	"os"
)

type CookieConfig struct {
	Domain   string
	Secure   bool
	SameSite string
}

func LoadCookieConfig() CookieConfig {
	env := os.Getenv("APP_ENV")

	if env == "production" {
		return CookieConfig{
			Domain:   os.Getenv("COOKIE_DOMAIN"),
			Secure:   true,
			SameSite: "None",
		}
	}

	// development / default
	return CookieConfig{
		Domain:   "",
		Secure:   false,
		SameSite: "Lax",
	}
}
