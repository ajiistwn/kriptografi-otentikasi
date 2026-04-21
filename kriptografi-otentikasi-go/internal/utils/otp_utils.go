package utils

import (
	"crypto/rand"
	"fmt"
	"math/big"

	"golang.org/x/crypto/bcrypt"
)

// OTPUtil defines the interface for OTP operations.
type OTPUtil interface {
	GenerateOTP(digits int) (string, error)
	HashOTP(otp string) (string, error)
	CompareOTP(hash string, otp string) error
}

// OTPUtilImpl provides concrete implementation for OTPUtil interface.
type OTPUtilImpl struct{}

// NewOTPUtil creates a new instance of OTPUtil.
func NewOTPUtil() OTPUtil {
	return OTPUtilImpl{}
}

// GenerateOTP generates a random OTP string with specified number of digits.
func (o OTPUtilImpl) GenerateOTP(digits int) (string, error) {
	if digits < 6 {
		return "", fmt.Errorf("OTP digits should be at least 6 for security")
	}

	max := new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(digits)), nil)

	// Generate random number in range [0, 10^digits)
	n, err := rand.Int(rand.Reader, max)
	if err != nil {
		return "", err
	}

	// Format with leading zeros if necessary
	return fmt.Sprintf("%0*d", digits, n), nil
}

// HashOTP hashes the OTP string using bcrypt.
func (o OTPUtilImpl) HashOTP(otp string) (string, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(otp), bcrypt.DefaultCost)
	return string(hash), err
}

// CompareOTP compares a hashed OTP with a plain text OTP.
func (o OTPUtilImpl) CompareOTP(hash string, otp string) error {
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(otp))
}

// --- Standalone functions (optional, kept for backward compatibility if needed) ---

// GenerateOTP standalone function (original implementation).
func GenerateOTP(digits int) (string, error) {
	if digits < 6 {
		return "", fmt.Errorf("OTP digits should be at least 6 for security")
	}

	max := new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(digits)), nil)

	// Generate random number in range [0, 10^digits)
	n, err := rand.Int(rand.Reader, max)
	if err != nil {
		return "", err
	}

	// Format with leading zeros if necessary
	return fmt.Sprintf("%0*d", digits, n), nil
}

// HashOTP standalone function (original implementation).
func HashOTP(otp string) (string, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(otp), bcrypt.DefaultCost)
	return string(hash), err
}

// CompareOTP standalone function (original implementation).
func CompareOTP(hash string, otp string) error {
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(otp))
}
