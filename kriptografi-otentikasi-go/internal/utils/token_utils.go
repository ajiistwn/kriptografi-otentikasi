package utils

import (
	"crypto/rand"
	"encoding/base64"
	"fmt"
)

type TokenUtil interface {
	GenerateSecureToken(length int) (string, error)
}

func GenerateSecureToken(length int) (string, error) {
	if length <= 0 {
		return "", fmt.Errorf("length must be greater than 0")
	}

	bytes := make([]byte, length)
	_, err := rand.Read(bytes)
	if err != nil {
		return "", fmt.Errorf("failed to generate secure token: %w", err)
	}

	return base64.URLEncoding.EncodeToString(bytes)[:length], nil
}
