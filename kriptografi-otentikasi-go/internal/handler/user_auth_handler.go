package handler

import (
	"fmt"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"

	"github.com/ajiistwn/kriptografi-otentikasi-go/config"
	"github.com/ajiistwn/kriptografi-otentikasi-go/internal/model/request"
	"github.com/ajiistwn/kriptografi-otentikasi-go/internal/model/response"
	"github.com/ajiistwn/kriptografi-otentikasi-go/internal/service"
)

type UserAuthHandler interface {
	Register(c *fiber.Ctx) error
	VerifyOTPRegister(c *fiber.Ctx) error
	RequestOTPRegister(c *fiber.Ctx) error

	Login(c *fiber.Ctx) error
	VerifyOTPLogin(c *fiber.Ctx) error
	RequestOTPLogin(c *fiber.Ctx) error

	// CheckLogin(c *fiber.Ctx) error
	RefreshToken(c *fiber.Ctx) error

	Logout(c *fiber.Ctx) error

	GetProfil(c *fiber.Ctx) error
}

type userAuthHandler struct {
	service   service.UserAuthService
	cookieCfg config.CookieConfig
}

func NewUserAuthHandler(service service.UserAuthService, cookieCfg config.CookieConfig) *userAuthHandler {
	return &userAuthHandler{service: service, cookieCfg: cookieCfg}
}

// @Summary Register user
// @Description Registers a new user and sends OTP for verification
// @Tags User Auth
// @Accept json
// @Produce json
// @Param request body request.UserRegisterRequest true "User registration request"
// @Success 200 {object} response.OtpResponse "Mengirim Kode OTP"
// @Failure 400 "Invalid request"
// @Failure 500 "Internal server error"
// @Router /auth/register [post]
func (h *userAuthHandler) Register(c *fiber.Ctx) error {
	var req request.UserRegisterRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(response.ErrorResponse{
			Error: "invalid request",
		})
	}

	tmpToken, otpToken, err := h.service.Register(req.Nama, req.Email, req.Password)
	if err != nil {
		return c.Status(400).JSON(response.ErrorResponse{
			Error: err.Error(),
		})
	}
	return c.Status(200).JSON(response.OtpResponse{
		TmpToken: tmpToken,
		OtpToken: otpToken,
	})
}

// @Summary Verifikasi OTP register user
// @Description Verifies the OTP code sent during user registration
// @Tags User Auth
// @Accept json
// @Produce json
// @Param request body request.VerifyOTPRequest true "OTP verification request"
// @Success 200 {object} response.SuccessVerifyOTPLoginResponse "OTP register user berhasil diverifikasi, user terdaftar"
// @Failure 400 "Invalid OTP or request"
// @Failure 500 "Invalid server error"
// @Router /auth/register/otp/verify [post]
func (h *userAuthHandler) VerifyOTPRegister(c *fiber.Ctx) error {
	var req request.VerifyOTPRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(response.ErrorResponse{
			Error: "invalid request",
		})
	}

	err := h.service.VerifyOTPRegister(req.TmpToken, req.OtpToken, req.OTP)
	if err != nil {
		return c.Status(400).JSON(response.ErrorResponse{
			Error: err.Error(),
		})
	}
	return c.Status(200).JSON(response.MessageResponse{
		Message: "OTP verified registration successfully",
	})
}

// @Summary Request OTP register user
// @Description Requests a new OTP to be sent for user registration
// @Tags User Auth
// @Accept json
// @Produce json
// @Param request body request.RequestOTPRequest true "Request OTP request"
// @Success 200 {object} response.OtpResponse "OTP register user berhasil dikirim ulang"
// @Failure 400 "Invalid request"
// @Failure 500 "Internal server error"
// @Router /auth/register/otp/resend [post]
func (h *userAuthHandler) RequestOTPRegister(c *fiber.Ctx) error {
	var req request.RequestOTPRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(response.ErrorResponse{
			Error: "invalid request",
		})
	}

	TmpToken, OtpToken, err := h.service.RequestOTPRegister(req.TmpToken)
	if err != nil {
		return c.Status(400).JSON(response.ErrorResponse{
			Error: err.Error(),
		})
	}
	return c.Status(200).JSON(response.OtpResponse{
		TmpToken: TmpToken,
		OtpToken: OtpToken,
	})
}

// @Summary Login user
// @Description Authenticates user and sends OTP for verification
// @Tags User Auth
// @Accept json
// @Produce json
// @Param request body request.UserLoginRequest true "User login request"
// @Success 200 {object} response.OtpResponse "Mengirim Kode OTP login user"
// @Failure 400 "Invalid credentials or request"
// @Failure 500 "Internal server error"
// @Router /auth/login [post]
func (h *userAuthHandler) Login(c *fiber.Ctx) error {
	var req request.UserLoginRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(response.ErrorResponse{
			Error: "invalid request",
		})
	}

	TmpToken, OtpToken, err := h.service.Login(req.Email, req.Password)
	if err != nil {
		return c.Status(400).JSON(response.ErrorResponse{
			Error: err.Error(),
		})
	}
	return c.Status(200).JSON(response.OtpResponse{
		TmpToken: TmpToken,
		OtpToken: OtpToken,
	})
}

// @Summary Verifikasi OTP login user
// @Description Verifies the OTP code sent during user login
// @Tags User Auth
// @Accept json
// @Produce json
// @Param request body request.VerifyOTPRequest true "OTP verification request"
// @Success 200 {object} response.SuccessVerifyOTPLoginResponse "OTP register user berhasil diverifikasi, user terdaftar"
// @Failure 400 "Invalid OTP or request"
// @Failure 500 "Internal server error"
// @Router /auth/login/otp/verify [post]
func (h *userAuthHandler) VerifyOTPLogin(c *fiber.Ctx) error {
	var req request.VerifyOTPRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(response.ErrorResponse{
			Error: "invalid request",
		})
	}

	accessToken, refreshToken, err := h.service.VerifyOTPLogin(req.TmpToken, req.OtpToken, req.OTP)
	if err != nil {
		return c.Status(400).JSON(response.ErrorResponse{
			Error: err.Error(),
		})
	}

	c.Cookie(&fiber.Cookie{
		Name:  "refresh_token",
		Value: refreshToken,

		HTTPOnly: true,
		Secure:   h.cookieCfg.Secure,
		SameSite: h.cookieCfg.SameSite,

		Path:    "/",
		Domain:  h.cookieCfg.Domain,
		Expires: time.Now().Add(7 * 24 * time.Hour),
	})

	return c.Status(200).JSON(response.SuccessVerifyOTPLoginResponse{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		CreatedAt:    time.Now().Format(time.RFC3339),
		ExpiresAt:    time.Now().Add(24 * time.Hour).Format(time.RFC3339),
	})
}

// @Summary Request OTP login user
// @Description Requests a new OTP to be sent for user login
// @Tags User Auth
// @Accept json
// @Produce json
// @Param request body request.RequestOTPRequest true "Request OTP request"
// @Success 200 {object} response.OtpResponse "OTP login user berhasil dikirim ulang"
// @Failure 400 "Invalid request"
// @Failure 500 "Internal server error"
// @Router /auth/login/otp/resend [post]
func (h *userAuthHandler) RequestOTPLogin(c *fiber.Ctx) error {
	var req request.RequestOTPRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(response.ErrorResponse{
			Error: "invalid request",
		})
	}

	TmpToken, OtpToken, err := h.service.RequestOTPLogin(req.TmpToken)
	if err != nil {
		return c.Status(400).JSON(response.ErrorResponse{
			Error: err.Error(),
		})
	}
	return c.Status(200).JSON(response.OtpResponse{
		TmpToken: TmpToken,
		OtpToken: OtpToken,
	})
}

// @Summary Refresh token user
// @Description Refreshes the user access token using refresh token
// @Tags User Auth
// @Accept json
// @Produce json
// @Success 200 {object} response.SuccessVerifyOTPLoginResponse "Refresh token user success"
// @Failure 400 "Invalid refresh token or request"
// @Failure 500 "Internal server error"
// @Router /auth/refresh-token [post]
func (h *userAuthHandler) RefreshToken(c *fiber.Ctx) error {
	// var req request.RefreshTokenRequest

	// if err := c.BodyParser(&req); err != nil {
	// 	return c.Status(400).JSON(response.ErrorResponse{
	// 		Error: "invalid request",
	// 	})
	// }
	// 1️⃣ Ambil refresh token dari cookie
	refreshToken := c.Cookies("refresh_token")
	fmt.Println("Refresh Token from Cookie:", refreshToken)
	if refreshToken == "" {
		return c.Status(401).JSON(response.ErrorResponse{
			Error: "refresh token missing",
		})
	}

	// SCAN 0 MATCH refresh_token:e8kVcBSRwq4EE6KRPtEydTafT3LyVwVS COUNT 100
	// GET refresh:e8kVcBSRwq4EE6KRPtEydTafT3LyVwVS

	accessToken, refreshToken, err := h.service.RefreshToken(refreshToken)
	if err != nil {
		fmt.Println("Error refreshing token:", err)
		return c.Status(400).JSON(response.ErrorResponse{
			Error: err.Error(),
		})
	}

	if err != nil {
		// 🔥 HAPUS COOKIE kalau token invalid
		c.Cookie(&fiber.Cookie{
			Name:     "refresh_token",
			Value:    "",
			HTTPOnly: true,
			Secure:   h.cookieCfg.Secure,
			Path:     "/",
			Domain:   h.cookieCfg.Domain,
			Expires:  time.Now().Add(-1 * time.Hour),
		})

		return c.Status(401).JSON(response.ErrorResponse{
			Error: "invalid refresh token",
		})
	}

	c.Cookie(&fiber.Cookie{
		Name:  "refresh_token",
		Value: refreshToken,

		HTTPOnly: true,
		Secure:   h.cookieCfg.Secure,
		SameSite: h.cookieCfg.SameSite,

		Path:    "/",
		Domain:  h.cookieCfg.Domain,
		Expires: time.Now().Add(7 * 24 * time.Hour),
	})

	return c.Status(200).JSON(response.SuccessVerifyOTPLoginResponse{
		AccessToken:  accessToken,
		CreatedAt:    time.Now().Format(time.RFC3339),
		ExpiresAt:    time.Now().Add(24 * time.Hour).Format(time.RFC3339),
		RefreshToken: refreshToken,
	})
}

// @Summary Logout user
// @Description Logs out the currently logged in user, invalidating the refresh token
// @Tags User Auth
// @Security BearerAuth
// @Security RefreshTokenCookie
// @Produce json
// @Success 200 {object} response.MessageResponse "Logout successful"
// @Failure 400 "Bad request or invalid token"
// @Failure 500 "Internal server error"
// @Router /auth/logout [post]
func (h *userAuthHandler) Logout(c *fiber.Ctx) error {
	// Ambil user_id dari locals (ini didapat dari middleware auth berdasarkan access token)
	userID, ok := c.Locals("user_id").(uuid.UUID)
	if !ok {
		// Ini seharusnya tidak terjadi jika middleware auth berjalan dengan benar
		return c.Status(400).JSON(response.ErrorResponse{
			Error: "Invalid user_id type or missing from context",
		})
	}
	fmt.Println("User ID from Context during Logout:", userID)

	// Ambil refresh token dari cookie
	refreshToken := c.Cookies("refresh_token") // Sesuaikan nama cookienya jika berbeda
	if refreshToken == "" {
		// Jika tidak ada cookie refresh token, anggap logout berhasil
		// atau bisa juga dianggap sebagai error jika harus ada.
		// Disini kita anggap berhasil karena tidak ada token untuk dinonaktifkan.
		return c.Status(200).JSON(response.MessageResponse{
			Message: "Logged out successfully. No refresh token cookie found.",
		})
	}
	fmt.Println("Refresh Token from Cookie during Logout:", refreshToken)

	// Panggil service untuk menangani logout (hapus refresh token dari redis)
	err := h.service.Logout(userID, refreshToken)
	if err != nil {
		return c.Status(500).JSON(response.ErrorResponse{
			Error: err.Error(),
		})
	}

	// Hapus cookie refresh token dari client
	// c.ClearCookie("refresh_token") // Sesuaikan nama cookienya
	c.Cookie(&fiber.Cookie{
		Name:     "refresh_token",
		Value:    "",
		HTTPOnly: true,
		Secure:   h.cookieCfg.Secure,
		SameSite: h.cookieCfg.SameSite,
		Path:     "/",
		Domain:   h.cookieCfg.Domain,
		Expires:  time.Now().Add(-24 * time.Hour),
		MaxAge:   -1,
	})

	// Kembalikan respons sukses
	return c.Status(200).JSON(response.MessageResponse{
		Message: "Logged out successfully",
	})
}

// @Summary Profil user
// @Description Retrieves the profile information of the logged in user
// @Tags User Profil
// @Security BearerAuth
// @Security RefreshTokenCookie
// @Produce json
// @Success 200 {object} response.UserResponse "Profil user"
// @Failure 404 "Invalid request"
// @Failure 500 "Internal server error"
// @Router /user/profil [get]
func (h *userAuthHandler) GetProfil(c *fiber.Ctx) error {
	userID, ok := c.Locals("user_id").(uuid.UUID)
	fmt.Println("User ID from Context:", userID)
	if !ok {
		fmt.Println("Error retrieving user_id from context")
		return c.Status(400).JSON(fiber.Map{
			"error": "Invalid user_id type",
		})
	}

	// Ambil data user dari database
	user, err := h.service.GetProfil(userID)
	if err != nil {
		fmt.Printf("Error retrieving user profile: %v\n", err)
		return c.Status(404).JSON(fiber.Map{
			"error": "User not found",
		})
	}

	responseUser := response.UserResponse{
		ID:        user.ID,
		Name:      user.Nama,
		Email:     user.Email,
		CreatedAt: user.CreatedAt,
		UpdatedAt: user.UpdatedAt,
	}

	return c.JSON(responseUser)
}
