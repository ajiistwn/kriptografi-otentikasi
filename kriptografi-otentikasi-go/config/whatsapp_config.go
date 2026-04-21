package config

import (
	"os"
)

type WhatsappConfig struct {
	WhatsAppGatewayBaseURL string
}

func LoadWhatsappConfig() WhatsappConfig {
	return WhatsappConfig{
		WhatsAppGatewayBaseURL: os.Getenv("WHATSAPP_API_URL"), // ganti sesuai kebutuhan
	}
}
