// config/oauth.go
package config

import (
	"os"
	"strconv"
)

type AppConfig struct {
	AppBaseURL  string
	AppPort     int
	GoogleOAuth GoogleOAuthConfig
}

type GoogleOAuthConfig struct {
	ClientID         string
	ClientSecret     string
	AdminRedirectURL string
	WargaRedirectURL string
}

func LoadAppConfig() AppConfig {
	portStr := os.Getenv("APP_PORT")
	port, _ := strconv.Atoi(portStr)
	var baseURL string
	if os.Getenv("APP_BASE_URL") == "https://dev-api.kawasankita.space" {
		baseURL = os.Getenv("APP_BASE_URL")
	} else {
		baseURL = "http://localhost:" + portStr
	}

	return AppConfig{
		AppBaseURL: baseURL,
		AppPort:    port,
		GoogleOAuth: GoogleOAuthConfig{
			ClientID:         os.Getenv("GOOGLE_CLIENT_ID"),
			ClientSecret:     os.Getenv("GOOGLE_CLIENT_SECRET"),
			AdminRedirectURL: baseURL + "/api/admin/auth/google/callback",
			WargaRedirectURL: baseURL + "/api/warga/auth/google/callback",
		},
	}
}