package main

import (
	"fmt"
	"log"
	"os"

	"github.com/gofiber/fiber/v2"
	fiberLogger "github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/joho/godotenv"
	fiberSwagger "github.com/swaggo/fiber-swagger"

	"github.com/ajiistwn/kriptografi-otentikasi-go/bootstrap"
	"github.com/ajiistwn/kriptografi-otentikasi-go/database"
	"github.com/ajiistwn/kriptografi-otentikasi-go/routes"

	"github.com/ajiistwn/kriptografi-otentikasi-go/config"

	_ "github.com/ajiistwn/kriptografi-otentikasi-go/docs"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/recover"
)

// @title Kriptografi Otentikasi API
// @version 0.0.1
// @description API untuk testing kriptografi otentikasi matakuliah kriptografi.
// @termsOfService http://ajiistwn.github.io

// @contact.name Support Team
// @contact.url http://ajiistwn.github.io
// @contact.email ajiisetiawan09@gmail.com

// @license.name MIT
// @license.url https://opensource.org/licenses/MIT

// @host {servers}/api
// @schemes http
// @servers http://localhost:{port}
// @servers http://127.0.0.1:{port}

// @server.variables.servers.enum http://localhost:{port},http://127.0.0.1:{port}
// @server.variables.servers.default https://localhost:{port}
// @server.variables.servers.description Server API

// @server.variables.env.enum "",dev.
// @server.variables.env.default ""
// @server.variables.env.description Environment server

// @server.variables.port.enum 8088,8000
// @server.variables.port.default 8088
// @server.variables.port.description Port server lokal

// @tag.name Auth
// @tag.description Endpoint auth untuk login, register, dan refresh token

func main() {
	// Load environment variables from .env file
	if err := godotenv.Load(); err != nil {
		log.Println("⚠️ .env not loaded")
	}

	// Connect to the database
	database.ConnectDatabase()

	// Initialize Fiber app
	app := fiber.New(fiber.Config{
		AppName: "Wargaku Backend",
		ErrorHandler: func(c *fiber.Ctx, err error) error {
			code := fiber.StatusInternalServerError
			if e, ok := err.(*fiber.Error); ok {
				code = e.Code
			}

			log.Printf("🔥 %d | %s %s | %v",
				code, c.Method(), c.Path(), err)

			return c.Status(code).JSON(fiber.Map{
				"message": err.Error(),
			})
		},
	})

	// Middleware setup
	app.Use(fiberLogger.New())
	app.Use(recover.New())

	// CORS configuration
	corsConfig := config.LoadCORSConfig()
	app.Use(cors.New(cors.Config{
		AllowOrigins:     corsConfig.AllowOrigins,
		AllowMethods:     corsConfig.AllowMethods,
		AllowHeaders:     corsConfig.AllowHeaders,
		AllowCredentials: corsConfig.AllowCredentials,
	}))

	// inject ke routes
	container := bootstrap.NewContainer()
	routes.RegisterRoutes(app, container)

	// Serve docs folder
	// app.Static("/docs", "./docs") // biar swagger.json bisa diakses langsung

	// Swagger
	app.Get("/*", fiberSwagger.WrapHandler)
	// Swagger UI
	app.Get("/swagger/*", fiberSwagger.WrapHandler) // UI

	// Swagger JSON (opsional jika perlu URL langsung)
	app.Get("/swagger/doc.json", func(c *fiber.Ctx) error {
		return c.SendFile("./docs/swagger.json") // pastikan file swagger.json ada di ./docs
	})

	port := os.Getenv("APP_PORT")
	if port == "" {
		port = "8080"
	}

	fmt.Printf("🚀 Server running on port %s\n", port)
	log.Fatal(app.Listen(":" + port))
}
