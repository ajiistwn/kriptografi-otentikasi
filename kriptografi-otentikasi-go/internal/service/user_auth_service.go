package service

import (
	"errors"
	"fmt"
	"time"

	"github.com/ajiistwn/kriptografi-otentikasi-go/external/mail"
	"github.com/ajiistwn/kriptografi-otentikasi-go/external/redis"
	"github.com/ajiistwn/kriptografi-otentikasi-go/internal/model/entity"
	"github.com/ajiistwn/kriptografi-otentikasi-go/internal/repository"
	"github.com/ajiistwn/kriptografi-otentikasi-go/internal/utils"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

type UserAuthService interface {
	Register(nama, email, password string) (string, string, error)
	VerifyOTPRegister(tmpToken, otpToken, otp string) error
	RequestOTPRegister(TempToken string) (string, string, error)

	Login(email, password string) (string, string, error)
	VerifyOTPLogin(tmpToken, otpToken, otp string) (string, string, error)
	RequestOTPLogin(TempToken string) (string, string, error)

	RefreshToken(refreshToken string) (string, string, error)
	Logout(userID uuid.UUID, refreshToken string) error
	GetProfil(userID uuid.UUID) (*entity.User, error)
}

type userAuthService struct {
	userRepository repository.UserRepository
	mailer         *mail.Mailer
	redis          redis.RedisService
	jwtUtil        utils.JWTutil
	otpService     OTPService
}

func NewUserAuthService(
	userRepository repository.UserRepository,
	mailer *mail.Mailer,
	redis redis.RedisService,
	jwtUtil utils.JWTutil,
	otpService OTPService,
) UserAuthService {
	return &userAuthService{
		userRepository: userRepository,
		mailer:         mailer,
		redis:          redis,
		jwtUtil:        jwtUtil,
		otpService:     otpService,
	}
}

// Register user
func (s *userAuthService) Register(nama, email, password string) (string, string, error) {
	printProcessHeader("REGISTER")
	printData("Input Email", email)
	printData("Input Password Length", fmt.Sprintf("%d characters", len(password)))
	printData("Input Password", password)
	printData("Input Name", nama)

	// Check if user already exists
	printStepHeader("CHECK EXISTING USER")
	user, err := s.userRepository.FindByEmail(email)
	if err == nil && user.ID != uuid.Nil {
		printData("Status", "User already exists")
		printData("Existing User ID", user.ID.String())
		printData("Existing User Name", user.Nama)
		printData("Existing User Email", user.Email)
		printProcessFooter("REGISTER", "FAILED", "Email already registered")
		return "", "", errors.New("email already registered")
	}
	printData("Status", "User does not exist - proceeding with registration")

	// Check if registration is in progress (using Redis)
	printStepHeader("CHECK REGISTRATION PROGRESS")
	registrationKey := fmt.Sprintf("registration_in_progress:%s", email)
	_, err = s.redis.Get(registrationKey)
	if err == nil {
		printData("Status", "Registration already in progress")
		printData("Redis Key", registrationKey)
		printProcessFooter("REGISTER", "FAILED", "Registration already in progress")
		return "", "", errors.New("registration already in progress, please verify")
	}
	printData("Status", "No active registration found")

	// Hash password
	printStepHeader("HASH PASSWORD")
	printData("Raw Password", password)
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		printData("Error", fmt.Sprintf("Failed to hash password: %v", err))
		printProcessFooter("REGISTER", "FAILED", "Password hashing failed")
		return "", "", fmt.Errorf("failed to hash password: %w", err)
	}
	printData("Hashed Password", string(hashedPassword))

	// Generate OTP
	printStepHeader("GENERATE OTP")
	otp, err := s.otpService.GenerateAndStoreOTP(email, RegisterOTPType)
	if err != nil {
		printData("Error", fmt.Sprintf("Failed to generate OTP: %v", err))
		printProcessFooter("REGISTER", "FAILED", "OTP generation failed")
		return "", "", fmt.Errorf("failed to generate OTP: %w", err)
	}
	printData("Generated OTP", otp)

	// Generate tokens
	printStepHeader("GENERATE SECURE TOKENS")
	tmpToken, err := utils.GenerateSecureToken(32)
	if err != nil {
		printData("Error", fmt.Sprintf("Failed to generate temporary token: %v", err))
		printProcessFooter("REGISTER", "FAILED", "Temporary token generation failed")
		return "", "", fmt.Errorf("failed to generate temporary token: %w", err)
	}
	otpToken, err := utils.GenerateSecureToken(32)
	if err != nil {
		printData("Error", fmt.Sprintf("Failed to generate OTP token: %v", err))
		printProcessFooter("REGISTER", "FAILED", "OTP token generation failed")
		return "", "", fmt.Errorf("failed to generate OTP token: %w", err)
	}
	printData("Temporary Token", tmpToken)
	printData("OTP Token", otpToken)

	// Store user data temporarily in Redis
	printStepHeader("STORE USER DATA IN REDIS")
	userData := entity.User{
		ID:       uuid.New(),
		Nama:     nama,
		Email:    email,
		Password: string(hashedPassword),
	}

	// Store in Redis with TTL
	registrationKey = fmt.Sprintf("registration_in_progress:%s", email)
	tempUserDataKey := fmt.Sprintf("temp_user_%s", tmpToken)
	otpTokenEmailKey := fmt.Sprintf("otp_token_email:%s", otpToken)

	// Store registration progress flag
	err = s.redis.Set(registrationKey, "true", 5*time.Minute+5*time.Second)
	if err != nil {
		printData("Error", fmt.Sprintf("Failed to set registration progress flag: %v", err))
		printProcessFooter("REGISTER", "FAILED", "Redis storage failed")
		return "", "", fmt.Errorf("failed to store registration progress: %w", err)
	}
	printData("Redis Key (Progress)", registrationKey)
	printData("Value", "true")
	printData("TTL", "5m5s")

	// Store user data with temp token
	userDataJSON, _ := utils.ToJSON(userData)
	err = s.redis.Set(tempUserDataKey, userDataJSON, 5*time.Minute+5*time.Second)
	if err != nil {
		printData("Error", fmt.Sprintf("Failed to store user data: %v", err))
		printProcessFooter("REGISTER", "FAILED", "User data storage failed")
		return "", "", fmt.Errorf("failed to store user data: %w", err)
	}
	printData("Redis Key (User Data)", tempUserDataKey)
	printData("Stored User Data", userDataJSON)
	printData("TTL", "5m5s")

	// Store email with OTP token
	err = s.redis.Set(otpTokenEmailKey, email, 1*time.Minute+1*time.Second)
	if err != nil {
		printData("Error", fmt.Sprintf("Failed to store OTP token email: %v", err))
		printProcessFooter("REGISTER", "FAILED", "OTP token storage failed")
		return "", "", fmt.Errorf("failed to store OTP token email: %w", err)
	}
	printData("Redis Key (OTP Token)", otpTokenEmailKey)
	printData("Value", email)
	printData("TTL", "1m1s")

	// Send OTP via email
	printStepHeader("SEND OTP EMAIL")
	fmt.Printf("Sending OTP email to: %s\n", email)
	go func() {
		sendErr := s.mailer.Send(
			email,
			"Verifikasi pendaftaran akun user anda.",
			utils.OTPEmailTemplate(otp, "Registrasi"),
			mail.ContentTypeHTML,
		)
		if sendErr != nil {
			fmt.Printf("  • FAILED to send OTP email: %v\n", sendErr)
		} else {
			fmt.Printf("  • OTP email sent successfully to: %s\n", email)
		}
	}()
	printData("OTP Email Content", utils.OTPEmailTemplate(otp, "Registrasi"))

	printProcessFooter("REGISTER", "COMPLETED SUCCESSFULLY",
		fmt.Sprintf("Temporary Token: %s", tmpToken),
		fmt.Sprintf("OTP Token: %s", otpToken))
	return tmpToken, otpToken, nil
}

// Verify OTP Register
func (s *userAuthService) VerifyOTPRegister(tmpToken, otpToken, otp string) error {
	printProcessHeader("VERIFY OTP REGISTRATION")
	printData("Temporary Token", tmpToken)
	printData("OTP Token", otpToken)
	printData("Submitted OTP", otp)

	// Get user data from Redis
	printStepHeader("FETCH USER DATA FROM REDIS")
	tempUserDataKey := fmt.Sprintf("temp_user_%s", tmpToken)
	userDataJSON, err := s.redis.Get(tempUserDataKey)
	if err != nil || userDataJSON == "" {
		printData("Status", "Temporary token expired")
		printData("Redis Key", tempUserDataKey)
		printProcessFooter("VERIFY OTP REGISTRATION", "FAILED", "Temporary token expired")
		return errors.New("temporary token expired")
	}
	printData("Redis Key", tempUserDataKey)
	printData("Retrieved User Data", userDataJSON)

	otpTokenEmailKey := fmt.Sprintf("otp_token_email:%s", otpToken)
	email, err := s.redis.Get(otpTokenEmailKey)
	if err != nil || email == "" {
		printData("Status", "OTP token expired")
		printData("Redis Key", otpTokenEmailKey)
		printProcessFooter("VERIFY OTP REGISTRATION", "FAILED", "OTP token expired")
		return errors.New("OTP token expired")
	}
	printData("Redis Key", otpTokenEmailKey)
	printData("Retrieved Email", email)

	var userData entity.User
	err = utils.FromJSON(userDataJSON, &userData)
	if err != nil {
		printData("Error", fmt.Sprintf("Failed to parse user data: %v", err))
		printProcessFooter("VERIFY OTP REGISTRATION", "FAILED", "Invalid user data format")
		return errors.New("invalid user data")
	}
	printData("Parsed User Data", fmt.Sprintf("ID: %s, Name: %s, Email: %s", userData.ID, userData.Nama, userData.Email))

	if userData.Email != email {
		printData("Status", "Email mismatch")
		printData("User Data Email", userData.Email)
		printData("OTP Token Email", email)
		printProcessFooter("VERIFY OTP REGISTRATION", "FAILED", "Invalid OTP token")
		return errors.New("invalid OTP token")
	}

	// Verify OTP
	printStepHeader("VERIFY OTP")
	printData("Email", email)
	printData("Submitted OTP", otp)
	err = s.otpService.VerifyOTP(email, otp, RegisterOTPType)
	if err != nil {
		printData("Error", fmt.Sprintf("Invalid OTP verification: %v", err))
		printProcessFooter("VERIFY OTP REGISTRATION", "FAILED", "OTP verification failed")
		return fmt.Errorf("invalid OTP: %w", err)
	}
	printData("Status", "OTP verified successfully")

	// Save user to database
	printStepHeader("SAVE USER TO DATABASE")
	printData("User ID", userData.ID.String())
	printData("Name", userData.Nama)
	printData("Email", userData.Email)
	printData("Hashed Password", userData.Password)

	if err := s.userRepository.CreateUser(&userData); err != nil {
		printData("Error", fmt.Sprintf("Failed to create user in database: %v", err))
		printProcessFooter("VERIFY OTP REGISTRATION", "FAILED", "Database save failed")
		return fmt.Errorf("failed to create user: %w", err)
	}
	printData("Status", "User created in database successfully")

	// Clear Redis entries
	printStepHeader("CLEAR REDIS ENTRIES")
	registrationKey := fmt.Sprintf("registration_in_progress:%s", email)
	s.redis.Delete(registrationKey)
	s.redis.Delete(tempUserDataKey)
	s.redis.Delete(otpTokenEmailKey)

	printData("Deleted Keys",
		fmt.Sprintf("%s, %s, %s",
			registrationKey,
			tempUserDataKey,
			otpTokenEmailKey))
	printData("Status", "Redis entries cleared successfully")

	printProcessFooter("VERIFY OTP REGISTRATION", "COMPLETED SUCCESSFULLY")
	return nil
}

// Request OTP Register
func (s *userAuthService) RequestOTPRegister(TempToken string) (string, string, error) {
	printProcessHeader("REQUEST OTP REGISTRATION")
	printData("Temporary Token", TempToken)

	// Get user data from Redis
	printStepHeader("FETCH USER DATA FROM REDIS")
	tempUserDataKey := fmt.Sprintf("temp_user_%s", TempToken)
	userDataJSON, err := s.redis.Get(tempUserDataKey)
	if err != nil || userDataJSON == "" {
		printData("Status", "Temporary token expired")
		printData("Redis Key", tempUserDataKey)
		printProcessFooter("REQUEST OTP REGISTRATION", "FAILED", "Temporary token expired")
		return "", "", errors.New("temporary token expired")
	}
	printData("Redis Key", tempUserDataKey)
	printData("Retrieved User Data JSON", userDataJSON)

	var userData entity.User
	err = utils.FromJSON(userDataJSON, &userData)
	if err != nil {
		printData("Error", fmt.Sprintf("Failed to parse user data: %v", err))
		printProcessFooter("REQUEST OTP REGISTRATION", "FAILED", "Invalid user data format")
		return "", "", errors.New("invalid user data")
	}
	email := userData.Email
	printData("Retrieved Email", email)

	// Check if blocked
	printStepHeader("CHECK BLOCK STATUS")
	isBlocked, err := s.otpService.IsBlocked(email, RegisterOTPType)
	if err != nil {
		printData("Error", fmt.Sprintf("Failed to check block status: %v", err))
		printProcessFooter("REQUEST OTP REGISTRATION", "FAILED", "Block status check failed")
		return "", "", fmt.Errorf("failed to check block status: %w", err)
	}
	if isBlocked {
		printData("Status", "Account temporarily blocked")
		printData("Email", email)
		printProcessFooter("REQUEST OTP REGISTRATION", "FAILED", "Account temporarily blocked")
		return "", "", errors.New("account temporarily blocked due to too many failed attempts")
	}
	printData("Status", "Account is not blocked")

	// Regenerate OTP
	printStepHeader("REGENERATE OTP")
	otp, err := s.otpService.ResendOTP(email, RegisterOTPType)
	if err != nil {
		printData("Error", fmt.Sprintf("Failed to resend OTP: %v", err))
		printProcessFooter("REQUEST OTP REGISTRATION", "FAILED", "OTP regeneration failed")
		return "", "", fmt.Errorf("failed to resend OTP: %w", err)
	}
	printData("New OTP Generated", otp)

	// Generate new OTP token
	printStepHeader("GENERATE NEW OTP TOKEN")
	otpToken, err := utils.GenerateSecureToken(32)
	if err != nil {
		printData("Error", fmt.Sprintf("Failed to generate OTP token: %v", err))
		printProcessFooter("REQUEST OTP REGISTRATION", "FAILED", "OTP token generation failed")
		return "", "", fmt.Errorf("failed to generate OTP token: %w", err)
	}
	printData("New OTP Token", otpToken)

	// Update Redis with new OTP token
	printStepHeader("UPDATE REDIS WITH NEW OTP TOKEN")
	otpTokenEmailKey := fmt.Sprintf("otp_token_email:%s", otpToken)
	err = s.redis.Set(otpTokenEmailKey, email, 1*time.Minute+1*time.Second)
	if err != nil {
		printData("Error", fmt.Sprintf("Failed to store OTP token email: %v", err))
		printProcessFooter("REQUEST OTP REGISTRATION", "FAILED", "Redis update failed")
		return "", "", fmt.Errorf("failed to store OTP token email: %w", err)
	}
	printData("Redis Key (OTP Token)", otpTokenEmailKey)
	printData("Value", email)
	printData("TTL", "1m1s")

	// Send OTP via email
	printStepHeader("SEND NEW OTP EMAIL")
	fmt.Printf("Sending new OTP email to: %s\n", email)
	go func() {
		sendErr := s.mailer.Send(
			email,
			"Verifikasi pendaftaran akun user anda.",
			utils.OTPEmailTemplate(otp, "Registrasi"),
			mail.ContentTypeHTML,
		)
		if sendErr != nil {
			fmt.Printf("  • FAILED to send OTP email: %v\n", sendErr)
		} else {
			fmt.Printf("  • New OTP email sent successfully to: %s\n", email)
		}
	}()
	printData("New OTP Email Content", utils.OTPEmailTemplate(otp, "Registrasi"))

	printProcessFooter("REQUEST OTP REGISTRATION", "COMPLETED SUCCESSFULLY",
		fmt.Sprintf("Temp Token: %s", TempToken),
		fmt.Sprintf("New OTP Token: %s", otpToken))
	return TempToken, otpToken, nil
}

// Login user
func (s *userAuthService) Login(email, password string) (string, string, error) {
	printProcessHeader("LOGIN")
	printData("Input Email", email)
	printData("Input Password Length", fmt.Sprintf("%d characters", len(password)))
	printData("Input Password", password)

	user, err := s.userRepository.FindByEmail(email)
	if err != nil {
		printData("Status", "User not found")
		printData("Email", email)
		printProcessFooter("LOGIN", "FAILED", "User not found")
		return "", "", errors.New("user not found")
	}
	printData("User Found", fmt.Sprintf("ID: %s, Name: %s", user.ID, user.Nama))

	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password)); err != nil {
		printData("Status", "Invalid credentials")
		printData("Email", email)
		printData("Password Hash", user.Password)
		printProcessFooter("LOGIN", "FAILED", "Invalid credentials")
		return "", "", errors.New("invalid credentials")
	}
	printData("Status", "Password verified successfully")

	// Check if blocked
	printStepHeader("CHECK BLOCK STATUS")
	isBlocked, err := s.otpService.IsBlocked(email, LoginOTPType)
	if err != nil {
		printData("Error", fmt.Sprintf("Failed to check block status: %v", err))
		printProcessFooter("LOGIN", "FAILED", "Block status check failed")
		return "", "", fmt.Errorf("failed to check block status: %w", err)
	}
	if isBlocked {
		printData("Status", "Account temporarily blocked")
		printData("Email", email)
		printProcessFooter("LOGIN", "FAILED", "Account temporarily blocked")
		return "", "", errors.New("account temporarily blocked due to too many failed attempts")
	}
	printData("Status", "Account is not blocked")

	// Generate temporary tokens
	printStepHeader("GENERATE TEMPORARY TOKENS")
	tmpToken, err := utils.GenerateSecureToken(32)
	if err != nil {
		printData("Error", fmt.Sprintf("Failed to generate temporary token: %v", err))
		printProcessFooter("LOGIN", "FAILED", "Temporary token generation failed")
		return "", "", fmt.Errorf("failed to generate temporary token: %w", err)
	}
	otpToken, err := utils.GenerateSecureToken(32)
	if err != nil {
		printData("Error", fmt.Sprintf("Failed to generate OTP token: %v", err))
		printProcessFooter("LOGIN", "FAILED", "OTP token generation failed")
		return "", "", fmt.Errorf("failed to generate OTP token: %w", err)
	}
	printData("Temporary Token", tmpToken)
	printData("OTP Token", otpToken)

	// Generate and store OTP
	printStepHeader("GENERATE OTP FOR LOGIN")
	otp, err := s.otpService.GenerateAndStoreOTP(email, LoginOTPType)
	if err != nil {
		printData("Error", fmt.Sprintf("Failed to generate OTP: %v", err))
		printProcessFooter("LOGIN", "FAILED", "OTP generation failed")
		return "", "", fmt.Errorf("failed to generate OTP: %w", err)
	}
	printData("Generated OTP", otp)

	// Store temporary data in Redis
	printStepHeader("STORE TEMPORARY DATA IN REDIS")
	tempUserIdKey := fmt.Sprintf("temp_user_id:%s", tmpToken)
	otpTokenEmailKey := fmt.Sprintf("otp_token_email:%s", otpToken)

	err = s.redis.Set(tempUserIdKey, user.ID.String(), 5*time.Minute+5*time.Second)
	if err != nil {
		printData("Error", fmt.Sprintf("Failed to store temporary user ID: %v", err))
		printProcessFooter("LOGIN", "FAILED", "Temporary user ID storage failed")
		return "", "", fmt.Errorf("failed to store temporary user ID: %w", err)
	}
	printData("Redis Key (Temp User ID)", tempUserIdKey)
	printData("Value", user.ID.String())
	printData("TTL", "5m5s")

	err = s.redis.Set(otpTokenEmailKey, user.Email, 1*time.Minute+1*time.Second)
	if err != nil {
		printData("Error", fmt.Sprintf("Failed to store OTP token email: %v", err))
		printProcessFooter("LOGIN", "FAILED", "OTP token email storage failed")
		return "", "", fmt.Errorf("failed to store OTP token email: %w", err)
	}
	printData("Redis Key (OTP Token Email)", otpTokenEmailKey)
	printData("Value", user.Email)
	printData("TTL", "1m1s")

	// Send OTP via email
	printStepHeader("SEND OTP EMAIL")
	fmt.Printf("Sending OTP email to: %s\n", email)
	go func() {
		sendErr := s.mailer.Send(
			email,
			"Verifikasi login akun user Anda.",
			utils.OTPEmailTemplate(otp, "Login"),
			mail.ContentTypeHTML,
		)
		if sendErr != nil {
			fmt.Printf("  • FAILED to send OTP email: %v\n", sendErr)
		} else {
			fmt.Printf("  • OTP email sent successfully to: %s\n", email)
		}
	}()
	printData("OTP Email Content", utils.OTPEmailTemplate(otp, "Login"))

	printProcessFooter("LOGIN", "COMPLETED SUCCESSFULLY",
		fmt.Sprintf("Temporary Token: %s", tmpToken),
		fmt.Sprintf("OTP Token: %s", otpToken))
	return tmpToken, otpToken, nil
}

// Verify OTP Login
func (s *userAuthService) VerifyOTPLogin(tmpToken, otpToken, otp string) (string, string, error) {
	printProcessHeader("VERIFY OTP LOGIN")
	printData("Temporary Token", tmpToken)
	printData("OTP Token", otpToken)
	printData("Submitted OTP", otp)

	// Get user ID from Redis
	printStepHeader("FETCH USER ID FROM REDIS")
	tempUserIdKey := fmt.Sprintf("temp_user_id:%s", tmpToken)
	userIDStr, err := s.redis.Get(tempUserIdKey)
	if err != nil || userIDStr == "" {
		printData("Status", "Temporary token expired")
		printData("Redis Key", tempUserIdKey)
		printProcessFooter("VERIFY OTP LOGIN", "FAILED", "Temporary token expired")
		return "", "", errors.New("temporary token expired")
	}
	printData("Retrieved User ID", userIDStr)

	otpTokenEmailKey := fmt.Sprintf("otp_token_email:%s", otpToken)
	email, err := s.redis.Get(otpTokenEmailKey)
	if err != nil || email == "" {
		printData("Status", "OTP token expired")
		printData("Redis Key", otpTokenEmailKey)
		printProcessFooter("VERIFY OTP LOGIN", "FAILED", "OTP token expired")
		return "", "", errors.New("OTP token expired")
	}
	printData("Retrieved Email", email)

	// Verify OTP
	printStepHeader("VERIFY OTP")
	printData("Email", email)
	printData("Submitted OTP", otp)
	err = s.otpService.VerifyOTP(email, otp, LoginOTPType)
	if err != nil {
		printData("Error", fmt.Sprintf("Invalid OTP verification: %v", err))
		printProcessFooter("VERIFY OTP LOGIN", "FAILED", "OTP verification failed")
		return "", "", fmt.Errorf("invalid OTP: %w", err)
	}
	printData("Status", "OTP verified successfully")

	userID := uuid.MustParse(userIDStr)
	user, err := s.userRepository.DetailUser(userID)
	if err != nil {
		printData("Error", fmt.Sprintf("User not found in database: %v", err))
		printProcessFooter("VERIFY OTP LOGIN", "FAILED", "User not found in database")
		return "", "", errors.New("user not found")
	}
	printData("User Details Retrieved", fmt.Sprintf("ID: %s, Name: %s, Email: %s", user.ID, user.Nama, user.Email))

	// Generate JWT access token
	printStepHeader("GENERATE ACCESS TOKEN")
	accessToken, err := s.jwtUtil.GenerateToken(user.ID, user.Email, 24*time.Hour)
	if err != nil {
		printData("Error", fmt.Sprintf("Failed to generate access token: %v", err))
		printProcessFooter("VERIFY OTP LOGIN", "FAILED", "Access token generation failed")
		return "", "", fmt.Errorf("failed to generate access token: %w", err)
	}
	printData("Access Token Generated", accessToken)

	// Generate refresh token
	printStepHeader("GENERATE REFRESH TOKEN")
	refreshToken, err := utils.GenerateSecureToken(32)
	if err != nil {
		printData("Error", fmt.Sprintf("Failed to generate refresh token: %v", err))
		printProcessFooter("VERIFY OTP LOGIN", "FAILED", "Refresh token generation failed")
		return "", "", fmt.Errorf("failed to generate refresh token: %w", err)
	}
	printData("Refresh Token Generated", refreshToken)

	// Store refresh token in Redis with user ID
	printStepHeader("STORE REFRESH TOKEN IN REDIS")
	refreshKey := fmt.Sprintf("refresh:%s", refreshToken)
	err = s.redis.Set(refreshKey, user.ID.String(), 7*24*time.Hour+1*time.Second)
	if err != nil {
		printData("Error", fmt.Sprintf("Failed to store refresh token: %v", err))
		printProcessFooter("VERIFY OTP LOGIN", "FAILED", "Refresh token storage failed")
		return "", "", fmt.Errorf("failed to store refresh token: %w", err)
	}
	printData("Redis Key (Refresh)", refreshKey)
	printData("Value", user.ID.String())
	printData("TTL", "7d1s")

	// Clear temporary Redis entries
	printStepHeader("CLEAR TEMPORARY REDIS ENTRIES")
	s.redis.Delete(tempUserIdKey)
	s.redis.Delete(otpTokenEmailKey)
	printData("Cleared Keys", fmt.Sprintf("%s, %s", tempUserIdKey, otpTokenEmailKey))
	printData("Status", "Temporary Redis entries cleared successfully")

	printProcessFooter("VERIFY OTP LOGIN", "COMPLETED SUCCESSFULLY",
		fmt.Sprintf("Access Token: %s", accessToken),
		fmt.Sprintf("Refresh Token: %s", refreshToken))
	return accessToken, refreshToken, nil
}

// Request OTP Login
func (s *userAuthService) RequestOTPLogin(TempToken string) (string, string, error) {
	printProcessHeader("REQUEST OTP LOGIN")
	printData("Temporary Token", TempToken)

	// Get user ID from Redis
	printStepHeader("FETCH USER ID FROM REDIS")
	tempUserIdKey := fmt.Sprintf("temp_user_id:%s", TempToken)
	userIDStr, err := s.redis.Get(tempUserIdKey)
	if err != nil || userIDStr == "" {
		printData("Status", "Temporary token expired")
		printData("Redis Key", tempUserIdKey)
		printProcessFooter("REQUEST OTP LOGIN", "FAILED", "Temporary token expired")
		return "", "", errors.New("temporary token expired")
	}
	printData("Retrieved User ID", userIDStr)

	userID := uuid.MustParse(userIDStr)
	user, err := s.userRepository.DetailUser(userID)
	if err != nil {
		printData("Error", fmt.Sprintf("User not found in database: %v", err))
		printProcessFooter("REQUEST OTP LOGIN", "FAILED", "User not found in database")
		return "", "", errors.New("user not found")
	}
	printData("User Details", fmt.Sprintf("ID: %s, Name: %s, Email: %s", user.ID, user.Nama, user.Email))

	// Check if blocked
	printStepHeader("CHECK BLOCK STATUS")
	isBlocked, err := s.otpService.IsBlocked(user.Email, LoginOTPType)
	if err != nil {
		printData("Error", fmt.Sprintf("Failed to check block status: %v", err))
		printProcessFooter("REQUEST OTP LOGIN", "FAILED", "Block status check failed")
		return "", "", fmt.Errorf("failed to check block status: %w", err)
	}
	if isBlocked {
		printData("Status", "Account temporarily blocked")
		printData("Email", user.Email)
		printProcessFooter("REQUEST OTP LOGIN", "FAILED", "Account temporarily blocked")
		return "", "", errors.New("account temporarily blocked due to too many failed attempts")
	}
	printData("Status", "Account is not blocked")

	// Regenerate OTP
	printStepHeader("REGENERATE OTP")
	otp, err := s.otpService.ResendOTP(user.Email, LoginOTPType)
	if err != nil {
		printData("Error", fmt.Sprintf("Failed to resend OTP: %v", err))
		printProcessFooter("REQUEST OTP LOGIN", "FAILED", "OTP regeneration failed")
		return "", "", fmt.Errorf("failed to resend OTP: %w", err)
	}
	printData("New OTP Generated", otp)

	// Generate new OTP token
	printStepHeader("GENERATE NEW OTP TOKEN")
	otpToken, err := utils.GenerateSecureToken(32)
	if err != nil {
		printData("Error", fmt.Sprintf("Failed to generate OTP token: %v", err))
		printProcessFooter("REQUEST OTP LOGIN", "FAILED", "OTP token generation failed")
		return "", "", fmt.Errorf("failed to generate OTP token: %w", err)
	}
	printData("New OTP Token", otpToken)

	// Update Redis with new OTP token
	printStepHeader("UPDATE REDIS WITH NEW OTP TOKEN")
	otpTokenEmailKey := fmt.Sprintf("otp_token_email:%s", otpToken)
	err = s.redis.Set(otpTokenEmailKey, user.Email, 1*time.Minute+1*time.Second)
	if err != nil {
		printData("Error", fmt.Sprintf("Failed to store OTP token email: %v", err))
		printProcessFooter("REQUEST OTP LOGIN", "FAILED", "Redis update failed")
		return "", "", fmt.Errorf("failed to store OTP token email: %w", err)
	}
	printData("Redis Key (OTP Token)", otpTokenEmailKey)
	printData("Value", user.Email)
	printData("TTL", "1m1s")

	// Send OTP via email
	printStepHeader("SEND NEW OTP EMAIL")
	fmt.Printf("Sending new OTP email to: %s\n", user.Email)
	go func() {
		sendErr := s.mailer.Send(
			user.Email,
			"Verifikasi login akun user Anda.",
			utils.OTPEmailTemplate(otp, "Login"),
			mail.ContentTypeHTML,
		)
		if sendErr != nil {
			fmt.Printf("  • FAILED to send OTP email: %v\n", sendErr)
		} else {
			fmt.Printf("  • New OTP email sent successfully to: %s\n", user.Email)
		}
	}()
	printData("New OTP Email Content", utils.OTPEmailTemplate(otp, "Login"))

	printProcessFooter("REQUEST OTP LOGIN", "COMPLETED SUCCESSFULLY",
		fmt.Sprintf("Temp Token: %s", TempToken),
		fmt.Sprintf("New OTP Token: %s", otpToken))
	return TempToken, otpToken, nil
}

// RefreshToken user
func (s *userAuthService) RefreshToken(refreshToken string) (string, string, error) {
	printProcessHeader("REFRESH TOKEN")
	printData("Refresh Token", refreshToken)

	refreshKey := fmt.Sprintf("refresh:%s", refreshToken)

	userID, err := s.redis.Get(refreshKey)
	if err != nil || userID == "" {
		printData("Status", "Refresh token invalid or expired")
		printData("Redis Key", refreshKey)
		printProcessFooter("REFRESH TOKEN", "FAILED", "Invalid refresh token")
		return "", "", errors.New("invalid refresh token")
	}
	printData("Retrieved User ID", userID)

	user, err := s.userRepository.DetailUser(uuid.MustParse(userID))
	if err != nil {
		printData("Error", fmt.Sprintf("User not found in database: %v", err))
		printProcessFooter("REFRESH TOKEN", "FAILED", "User not found in database")
		return "", "", errors.New("user not found")
	}
	printData("User Details", fmt.Sprintf("ID: %s, Name: %s, Email: %s", user.ID, user.Nama, user.Email))

	// Generate new access token
	printStepHeader("GENERATE NEW ACCESS TOKEN")
	accessToken, err := s.jwtUtil.GenerateToken(user.ID, user.Email, 24*time.Hour)
	if err != nil {
		printData("Error", fmt.Sprintf("Failed to generate access token: %v", err))
		printProcessFooter("REFRESH TOKEN", "FAILED", "Access token generation failed")
		return "", "", fmt.Errorf("failed to generate access token: %w", err)
	}
	printData("New Access Token Generated", accessToken)

	// Generate new refresh token
	printStepHeader("GENERATE NEW REFRESH TOKEN")
	newRefreshToken, err := utils.GenerateSecureToken(32)
	if err != nil {
		printData("Error", fmt.Sprintf("Failed to generate new refresh token: %v", err))
		printProcessFooter("REFRESH TOKEN", "FAILED", "New refresh token generation failed")
		return "", "", fmt.Errorf("failed to generate new refresh token: %w", err)
	}
	printData("New Refresh Token Generated", newRefreshToken)

	// Store new refresh token in Redis
	printStepHeader("STORE NEW REFRESH TOKEN IN REDIS")
	newRefreshKey := fmt.Sprintf("refresh:%s", newRefreshToken)
	err = s.redis.Set(newRefreshKey, user.ID.String(), 7*24*time.Hour+1*time.Second)
	if err != nil {
		printData("Error", fmt.Sprintf("Failed to store new refresh token: %v", err))
		printProcessFooter("REFRESH TOKEN", "FAILED", "New refresh token storage failed")
		return "", "", fmt.Errorf("failed to store new refresh token: %w", err)
	}
	printData("Redis Key (New Refresh)", newRefreshKey)
	printData("Value", user.ID.String())
	printData("TTL", "7d1s")

	// Delete old refresh token
	printStepHeader("DELETE OLD REFRESH TOKEN")
	err = s.redis.Delete(refreshKey)
	if err != nil {
		printData("Error", fmt.Sprintf("Failed to delete old refresh token: %v", err))
		printProcessFooter("REFRESH TOKEN", "FAILED", "Old refresh token deletion failed")
		return "", "", fmt.Errorf("failed to delete old refresh token: %w", err)
	}
	printData("Redis Key (Old Refresh)", refreshKey)
	printData("Status", "Old refresh token deleted successfully")

	printProcessFooter("REFRESH TOKEN", "COMPLETED SUCCESSFULLY",
		fmt.Sprintf("New Access Token: %s", accessToken),
		fmt.Sprintf("New Refresh Token: %s", newRefreshToken))
	return accessToken, newRefreshToken, nil
}

func (s *userAuthService) Logout(userID uuid.UUID, refreshToken string) error {
	printProcessHeader("LOGOUT")
	printData("User ID", userID.String())
	printData("Refresh Token", refreshToken)

	refreshKey := fmt.Sprintf("refresh:%s", refreshToken)

	storedUserID, err := s.redis.Get(refreshKey)
	if err != nil || storedUserID == "" {
		printData("Status", "Token already expired or doesn't exist")
		printProcessFooter("LOGOUT", "COMPLETED SUCCESSFULLY", "Token was already expired")
		return nil // Token already expired or doesn't exist
	}

	if storedUserID != userID.String() {
		// Potential security issue - someone trying to use someone else's refresh token
		printData("Security Alert", fmt.Sprintf("Refresh token mismatch - expected %s, got %s", userID.String(), storedUserID))
	}

	err = s.redis.Delete(refreshKey)
	if err != nil {
		printData("Error", fmt.Sprintf("Failed to delete refresh token from server: %v", err))
		printProcessFooter("LOGOUT", "FAILED", "Refresh token deletion failed")
		return fmt.Errorf("failed to delete refresh token from server: %w", err)
	}
	printData("Redis Key (Refresh)", refreshKey)
	printData("Status", "Refresh token deleted successfully")

	printProcessFooter("LOGOUT", "COMPLETED SUCCESSFULLY")
	return nil
}

func (s *userAuthService) GetProfil(userID uuid.UUID) (*entity.User, error) {
	printProcessHeader("GET PROFILE")
	printData("User ID", userID.String())

	user, err := s.userRepository.DetailUser(userID)
	if err != nil {
		printData("Error", fmt.Sprintf("User not found in database: %v", err))
		printProcessFooter("GET PROFILE", "FAILED", "User not found in database")
		return nil, errors.New("user not found")
	}
	printData("Profile Retrieved", fmt.Sprintf("ID: %s, Name: %s, Email: %s", user.ID, user.Nama, user.Email))

	printProcessFooter("GET PROFILE", "COMPLETED SUCCESSFULLY")
	return user, nil
}
