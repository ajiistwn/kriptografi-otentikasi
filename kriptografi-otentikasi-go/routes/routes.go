package routes

import (
	"github.com/ajiistwn/kriptografi-otentikasi-go/bootstrap"
	"github.com/ajiistwn/kriptografi-otentikasi-go/internal/middleware"
	"github.com/gofiber/fiber/v2"
)

func RegisterRoutes(app *fiber.App, container *bootstrap.Container) {

	api := app.Group("/api")

	// Auth routes
	auth := api.Group("/auth")
	user := api.Group("/user")

	// User registration and login routes
	register := auth.Group("/register")
	register.Post("/", container.UserAuthHandler.Register)
	register.Post("/otp/verify", container.UserAuthHandler.VerifyOTPRegister)
	register.Post("/otp/resend", container.UserAuthHandler.RequestOTPRegister)

	// User login routes
	login := auth.Group("/login")
	login.Post("/", container.UserAuthHandler.Login)
	login.Post("/otp/verify", container.UserAuthHandler.VerifyOTPLogin)
	login.Post("/otp/resend", container.UserAuthHandler.RequestOTPLogin)

	// Token refresh route
	auth.Post("/refresh-token", container.UserAuthHandler.RefreshToken)
	// Logout route

	authProtected := auth.Group("/", middleware.NewAuthMiddleware(container.JWTUtil))
	authProtected.Post("/logout", container.UserAuthHandler.Logout)

	// Protected user profile route
	userProtected := user.Group("/", middleware.NewAuthMiddleware(container.JWTUtil))
	userProtected.Get("/profile", container.UserAuthHandler.GetProfil)

	api.Get("/health", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{"status": "ok"})
	})

}
