package config

import "os"

type DuitkuConfig struct {
	MerchantCode string
	ApiKey       string
	BaseURL      string // https://sandbox.duitku.com atau production
	CallbackURL  string
	ReturnURL    string
	ExpiryPeriod int
}

func LoadDuitkuConfig() DuitkuConfig {
	return DuitkuConfig{
		MerchantCode: os.Getenv("DUITKU_MERCHANT_CODE"),
		ApiKey:       os.Getenv("DUITKU_API_KEY"),
		// BaseURL:      os.Getenv("DUITKU_BASE_URL"),
		// CallbackURL:  os.Getenv("DUITKU_CALLBACK_URL"),
		// ReturnURL:    os.Getenv("DUITKU_RETURN_URL"),
	}
}
