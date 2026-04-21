package service

import (
	"fmt"
	"time"

	"github.com/ajiistwn/kriptografi-otentikasi-go/external/redis"
	"github.com/ajiistwn/kriptografi-otentikasi-go/internal/utils"
)

// Helper function untuk mencetak border proses
func printProcessHeader(processName string) {
	fmt.Printf("\n%s\n", time.Now().Format("2006-01-02 15:04:05.000"))
	fmt.Println("================================================================================")
	fmt.Printf("= %-76s =\n", " "+processName+" PROCESS STARTED ")
	fmt.Println("================================================================================")
}

// Helper function untuk mencetak border langkah
func printStepHeader(stepName string) {
	fmt.Println("------------------------------------------------------------------------------")
	fmt.Printf("  STEP: %s\n", stepName)
	fmt.Println("------------------------------------------------------------------------------")
}

// Helper function untuk mencetak data dengan indentasi
func printData(label, value string) {
	fmt.Printf("  • %-25s: %s\n", label, value)
}

// Helper function untuk mencetak border proses selesai
func printProcessFooter(processName, status string, details ...string) {
	fmt.Println("================================================================================")
	fmt.Printf("= %-76s =\n", " "+processName+" PROCESS "+status)
	fmt.Println("================================================================================")
	for _, detail := range details {
		fmt.Println("  • " + detail)
	}
	fmt.Println("================================================================================\n")
}

const (
	MaxOTPAttempts      = 5
	OTPAttemptWindow    = 15 * time.Minute
	OTPTTL              = 2 * time.Minute
	OTPBlockingDuration = 15 * time.Minute
	LoginOTPType        = "login"
	RegisterOTPType     = "register"
)

type OTPService interface {
	GenerateAndStoreOTP(email, otpType string) (string, error)
	VerifyOTP(email, otp, otpType string) error
	ResendOTP(email, otpType string) (string, error)
	ClearOTPData(email, otpType string) error
	IncrementFailedAttempt(email, otpType string) error
	ResetFailedAttempts(email, otpType string) error
	IsBlocked(email, otpType string) (bool, error)
}

type otpService struct {
	redis   redis.RedisService
	otpUtil utils.OTPUtil
}

func NewOTPService(redis redis.RedisService, otpUtil utils.OTPUtil) OTPService {
	return &otpService{
		redis:   redis,
		otpUtil: otpUtil,
	}
}

func (s *otpService) GenerateAndStoreOTP(email, otpType string) (string, error) {
	printProcessHeader(fmt.Sprintf("GENERATE OTP (%s)", otpType))
	printData("Email", email)
	printData("OTP Type", otpType)

	// Check block status
	printStepHeader("CHECK BLOCK STATUS")
	isBlocked, err := s.IsBlocked(email, otpType)
	if err != nil {
		printData("Error", fmt.Sprintf("Failed to check block status: %v", err))
		printProcessFooter(fmt.Sprintf("GENERATE OTP (%s)", otpType), "FAILED", "Block status check failed")
		return "", fmt.Errorf("failed to check block status: %w", err)
	}

	if isBlocked {
		printData("Status", "Account is blocked")
		printProcessFooter(fmt.Sprintf("GENERATE OTP (%s)", otpType), "FAILED", "Account temporarily blocked")
		return "", fmt.Errorf("account temporarily blocked due to too many failed attempts")
	}
	printData("Status", "Account is not blocked")

	// Generate OTP
	printStepHeader("GENERATE OTP VALUE")
	otp, err := s.otpUtil.GenerateOTP(6)
	if err != nil {
		printData("Error", fmt.Sprintf("Failed to generate OTP: %v", err))
		printProcessFooter(fmt.Sprintf("GENERATE OTP (%s)", otpType), "FAILED", "OTP generation failed")
		return "", fmt.Errorf("failed to generate OTP: %w", err)
	}
	printData("Generated OTP", otp)

	// Hash OTP
	printStepHeader("HASH OTP")
	hashedOTP, err := s.otpUtil.HashOTP(otp)
	if err != nil {
		printData("Error", fmt.Sprintf("Failed to hash OTP: %v", err))
		printProcessFooter(fmt.Sprintf("GENERATE OTP (%s)", otpType), "FAILED", "OTP hashing failed")
		return "", fmt.Errorf("failed to hash OTP: %w", err)
	}
	printData("Hashed OTP", hashedOTP)

	// Store OTP in Redis
	printStepHeader("STORE OTP IN REDIS")
	otpKey := fmt.Sprintf("otp:%s:%s", otpType, email)
	err = s.redis.Set(otpKey, hashedOTP, OTPTTL)
	if err != nil {
		printData("Error", fmt.Sprintf("Failed to store OTP in Redis: %v", err))
		printProcessFooter(fmt.Sprintf("GENERATE OTP (%s)", otpType), "FAILED", "Redis storage failed")
		return "", fmt.Errorf("failed to store OTP in Redis: %w", err)
	}
	printData("Redis Key", otpKey)
	printData("Value", hashedOTP)
	printData("TTL", fmt.Sprintf("%v", OTPTTL))

	printProcessFooter(fmt.Sprintf("GENERATE OTP (%s)", otpType), "COMPLETED SUCCESSFULLY",
		fmt.Sprintf("OTP: %s", otp),
		fmt.Sprintf("Hashed OTP: %s", hashedOTP))
	return otp, nil
}

func (s *otpService) VerifyOTP(email, otp, otpType string) error {
	printProcessHeader(fmt.Sprintf("VERIFY OTP (%s)", otpType))
	printData("Email", email)
	printData("OTP Type", otpType)
	printData("Submitted OTP", otp)

	// Get stored OTP from Redis
	printStepHeader("FETCH STORED OTP FROM REDIS")
	otpKey := fmt.Sprintf("otp:%s:%s", otpType, email)
	storedHashedOTP, err := s.redis.Get(otpKey)
	if err != nil || storedHashedOTP == "" {
		printData("Status", "OTP not found or expired")
		printData("Redis Key", otpKey)
		printProcessFooter(fmt.Sprintf("VERIFY OTP (%s)", otpType), "FAILED", "OTP not found or expired")
		return fmt.Errorf("OTP not found or expired")
	}
	printData("Retrieved Hashed OTP", storedHashedOTP)

	// Compare OTP
	printStepHeader("COMPARE OTP")
	err = s.otpUtil.CompareOTP(storedHashedOTP, otp)
	if err != nil {
		printData("Status", "Invalid OTP provided")
		printData("Error", fmt.Sprintf("Invalid OTP comparison: %v", err))

		// Increment failed attempt counter
		incErr := s.IncrementFailedAttempt(email, otpType)
		if incErr != nil {
			printData("Warning", fmt.Sprintf("Failed to increment failed attempt: %v", incErr))
		}

		printProcessFooter(fmt.Sprintf("VERIFY OTP (%s)", otpType), "FAILED", "Invalid OTP provided")
		return fmt.Errorf("invalid OTP")
	}
	printData("Status", "OTP verified successfully")

	// Reset failed attempts on successful verification
	printStepHeader("RESET FAILED ATTEMPTS")
	s.ResetFailedAttempts(email, otpType)
	printData("Action", "Failed attempts reset after successful verification")

	// Clear OTP after successful verification
	printStepHeader("CLEAR OTP DATA")
	s.ClearOTPData(email, otpType)
	printData("Action", "OTP data cleared after successful verification")

	printProcessFooter(fmt.Sprintf("VERIFY OTP (%s)", otpType), "COMPLETED SUCCESSFULLY")
	return nil
}

func (s *otpService) ResendOTP(email, otpType string) (string, error) {
	printProcessHeader(fmt.Sprintf("RESEND OTP (%s)", otpType))
	printData("Email", email)
	printData("OTP Type", otpType)

	// Check block status
	printStepHeader("CHECK BLOCK STATUS")
	isBlocked, err := s.IsBlocked(email, otpType)
	if err != nil {
		printData("Error", fmt.Sprintf("Failed to check block status: %v", err))
		printProcessFooter(fmt.Sprintf("RESEND OTP (%s)", otpType), "FAILED", "Block status check failed")
		return "", fmt.Errorf("failed to check block status: %w", err)
	}

	if isBlocked {
		printData("Status", "Account is blocked")
		printProcessFooter(fmt.Sprintf("RESEND OTP (%s)", otpType), "FAILED", "Account temporarily blocked")
		return "", fmt.Errorf("account temporarily blocked due to too many failed attempts")
	}
	printData("Status", "Account is not blocked")

	// Generate new OTP
	printStepHeader("GENERATE NEW OTP")
	otp, err := s.otpUtil.GenerateOTP(6)
	if err != nil {
		printData("Error", fmt.Sprintf("Failed to generate OTP: %v", err))
		printProcessFooter(fmt.Sprintf("RESEND OTP (%s)", otpType), "FAILED", "OTP generation failed")
		return "", fmt.Errorf("failed to generate OTP: %w", err)
	}
	printData("New OTP Generated", otp)

	// Hash new OTP
	printStepHeader("HASH NEW OTP")
	hashedOTP, err := s.otpUtil.HashOTP(otp)
	if err != nil {
		printData("Error", fmt.Sprintf("Failed to hash OTP: %v", err))
		printProcessFooter(fmt.Sprintf("RESEND OTP (%s)", otpType), "FAILED", "OTP hashing failed")
		return "", fmt.Errorf("failed to hash OTP: %w", err)
	}
	printData("Hashed OTP", hashedOTP)

	// Store new OTP in Redis
	printStepHeader("STORE NEW OTP IN REDIS")
	otpKey := fmt.Sprintf("otp:%s:%s", otpType, email)
	err = s.redis.Set(otpKey, hashedOTP, OTPTTL)
	if err != nil {
		printData("Error", fmt.Sprintf("Failed to store OTP in Redis: %v", err))
		printProcessFooter(fmt.Sprintf("RESEND OTP (%s)", otpType), "FAILED", "Redis storage failed")
		return "", fmt.Errorf("failed to store OTP in Redis: %w", err)
	}
	printData("Redis Key", otpKey)
	printData("Value", hashedOTP)
	printData("TTL", fmt.Sprintf("%v", OTPTTL))

	printProcessFooter(fmt.Sprintf("RESEND OTP (%s)", otpType), "COMPLETED SUCCESSFULLY",
		fmt.Sprintf("New OTP: %s", otp),
		fmt.Sprintf("Hashed OTP: %s", hashedOTP))
	return otp, nil
}

func (s *otpService) ClearOTPData(email, otpType string) error {
	printProcessHeader(fmt.Sprintf("CLEAR OTP DATA (%s)", otpType))
	printData("Email", email)
	printData("OTP Type", otpType)

	otpKey := fmt.Sprintf("otp:%s:%s", otpType, email)
	err := s.redis.Delete(otpKey)
	if err != nil {
		printData("Error", fmt.Sprintf("Failed to clear OTP data: %v", err))
		printProcessFooter(fmt.Sprintf("CLEAR OTP DATA (%s)", otpType), "FAILED", "Redis deletion failed")
		return fmt.Errorf("failed to clear OTP data: %w", err)
	}
	printData("Redis Key", otpKey)
	printData("Status", "OTP data cleared successfully")

	printProcessFooter(fmt.Sprintf("CLEAR OTP DATA (%s)", otpType), "COMPLETED SUCCESSFULLY")
	return nil
}

func (s *otpService) IncrementFailedAttempt(email, otpType string) error {
	printProcessHeader(fmt.Sprintf("INCREMENT FAILED ATTEMPT (%s)", otpType))
	printData("Email", email)
	printData("OTP Type", otpType)

	attemptKey := fmt.Sprintf("otp_attempts:%s:%s", otpType, email)
	blockKey := fmt.Sprintf("otp_blocked:%s:%s", otpType, email)

	// Check if already blocked
	printStepHeader("CHECK IF ALREADY BLOCKED")
	isBlocked, err := s.IsBlocked(email, otpType)
	if err != nil {
		printData("Error", fmt.Sprintf("Error checking block status: %v", err))
		printProcessFooter(fmt.Sprintf("INCREMENT FAILED ATTEMPT (%s)", otpType), "FAILED", "Block status check failed")
		return err
	}
	if isBlocked {
		printData("Status", "Account is already blocked")
		printProcessFooter(fmt.Sprintf("INCREMENT FAILED ATTEMPT (%s)", otpType), "FAILED", "Account is already blocked")
		return fmt.Errorf("account is already blocked")
	}
	printData("Status", "Account is not blocked")

	// Get current attempt count
	printStepHeader("GET CURRENT ATTEMPT COUNT")
	currentCountStr, err := s.redis.Get(attemptKey)
	if err != nil {
		printData("Info", "No previous attempts found, starting with 0")
		currentCountStr = "0"
	}

	var currentCount int
	fmt.Sscanf(currentCountStr, "%d", &currentCount)
	currentCount++
	printData("Current Attempt Count", fmt.Sprintf("%d", currentCount))

	if currentCount >= MaxOTPAttempts {
		// Block the account
		printStepHeader("BLOCK ACCOUNT DUE TO MAX ATTEMPTS")
		printData("Max Attempts Reached", fmt.Sprintf("%d", MaxOTPAttempts))
		printData("Block Duration", fmt.Sprintf("%v", OTPBlockingDuration))

		err = s.redis.Set(blockKey, "blocked", OTPBlockingDuration)
		if err != nil {
			printData("Error", fmt.Sprintf("Failed to block account: %v", err))
			printProcessFooter(fmt.Sprintf("INCREMENT FAILED ATTEMPT (%s)", otpType), "FAILED", "Account blocking failed")
			return fmt.Errorf("failed to block account: %w", err)
		}

		// Clear attempt counter
		s.redis.Delete(attemptKey)
		printData("Account Status", "Blocked successfully")
		printData("Action", "Cleared attempt counter")

		printProcessFooter(fmt.Sprintf("INCREMENT FAILED ATTEMPT (%s)", otpType), "COMPLETED WITH BLOCKING", "Account temporarily blocked due to max attempts")
		return fmt.Errorf("too many failed attempts. Account temporarily blocked")
	}

	// Update attempt count with TTL
	printStepHeader("UPDATE ATTEMPT COUNT")
	err = s.redis.Set(attemptKey, fmt.Sprintf("%d", currentCount), OTPAttemptWindow)
	if err != nil {
		printData("Error", fmt.Sprintf("Failed to update attempt count: %v", err))
		printProcessFooter(fmt.Sprintf("INCREMENT FAILED ATTEMPT (%s)", otpType), "FAILED", "Attempt count update failed")
		return fmt.Errorf("failed to update attempt count: %w", err)
	}
	printData("Redis Key", attemptKey)
	printData("Value", fmt.Sprintf("%d", currentCount))
	printData("TTL", fmt.Sprintf("%v", OTPAttemptWindow))

	printProcessFooter(fmt.Sprintf("INCREMENT FAILED ATTEMPT (%s)", otpType), "COMPLETED SUCCESSFULLY",
		fmt.Sprintf("Attempt count updated to %d", currentCount))
	return nil
}

func (s *otpService) ResetFailedAttempts(email, otpType string) error {
	printProcessHeader(fmt.Sprintf("RESET FAILED ATTEMPTS (%s)", otpType))
	printData("Email", email)
	printData("OTP Type", otpType)

	attemptKey := fmt.Sprintf("otp_attempts:%s:%s", otpType, email)
	err := s.redis.Delete(attemptKey)
	if err != nil {
		printData("Error", fmt.Sprintf("Failed to reset failed attempts: %v", err))
		printProcessFooter(fmt.Sprintf("RESET FAILED ATTEMPTS (%s)", otpType), "FAILED", "Redis deletion failed")
		return fmt.Errorf("failed to reset failed attempts: %w", err)
	}
	printData("Redis Key", attemptKey)
	printData("Status", "Failed attempts reset successfully")

	printProcessFooter(fmt.Sprintf("RESET FAILED ATTEMPTS (%s)", otpType), "COMPLETED SUCCESSFULLY")
	return nil
}

func (s *otpService) IsBlocked(email, otpType string) (bool, error) {
	printProcessHeader(fmt.Sprintf("CHECK BLOCK STATUS (%s)", otpType))
	printData("Email", email)
	printData("OTP Type", otpType)

	blockKey := fmt.Sprintf("otp_blocked:%s:%s", otpType, email)

	blockedValue, err := s.redis.Get(blockKey)
	if err != nil || blockedValue == "" {
		printData("Status", "NOT blocked")
		printData("Redis Key", blockKey)
		printData("Retrieved Value", blockedValue)

		printProcessFooter(fmt.Sprintf("CHECK BLOCK STATUS (%s)", otpType), "COMPLETED SUCCESSFULLY", "Account is NOT blocked")
		return false, nil
	}

	isBlocked := blockedValue == "blocked"
	printData("Status", fmt.Sprintf("%t", isBlocked))
	printData("Redis Key", blockKey)
	printData("Retrieved Value", blockedValue)

	printProcessFooter(fmt.Sprintf("CHECK BLOCK STATUS (%s)", otpType), "COMPLETED SUCCESSFULLY",
		fmt.Sprintf("Account blocked status: %t", isBlocked))
	return isBlocked, nil
}
