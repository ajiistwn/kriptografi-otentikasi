package middleware

import (
	"fmt"

	"github.com/ajiistwn/kriptografi-otentikasi-go/internal/utils"

	"github.com/gofiber/fiber/v2"
)

func NewAuthMiddleware(jwtUtil utils.JWTutil) fiber.Handler {
	return func(c *fiber.Ctx) error {
		authHeader := c.Get("Authorization")

		if authHeader == "" {
			return c.Status(401).JSON(fiber.Map{
				"error": "Authorization header required",
			})
		}

		var tokenString string
		fmt.Println("Authorization header:", authHeader)
		if len(authHeader) >= 7 && authHeader[:7] == "Bearer " {
			tokenString = authHeader[7:]
		} else {
			return c.Status(401).JSON(fiber.Map{
				"error": "Invalid authorization header format",
			})
		}
		fmt.Println("Token from Authorization header:", tokenString)

		claims, err := jwtUtil.VerifyToken(tokenString)

		if err != nil {
			return c.Status(401).JSON(fiber.Map{
				"error": "Invalid or expired token",
			})
		}

		if claims != nil {
			// Simpan claims ke context agar bisa diakses di handler
			c.Locals("user_id", claims.ID)
			c.Locals("user_email", claims.Email)
		}

		return c.Next()
	}
}
