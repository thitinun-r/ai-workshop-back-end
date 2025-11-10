package main

import (
	"log"

	"backend/config"
	"backend/middleware"
	"backend/routes"

	"github.com/gofiber/fiber/v2"
)

func main() {
	// Load configuration
	cfg := config.LoadConfig()

	// Create Fiber app
	app := fiber.New(fiber.Config{
		Immutable: true,
		AppName:   cfg.AppName,
	})

	// Setup middleware
	middleware.SetupMiddleware(app)

	// Welcome route
	app.Get("/", func(c *fiber.Ctx) error {
		return c.SendString("Welcome to " + cfg.AppName)
	})

	// Health check route
	app.Get("/health", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"status":  "OK",
			"app":     cfg.AppName,
			"version": "1.0.0",
		})
	})

	// Setup routes
	routes.SetupRoutes(app)

	// Static files (optional)
	// app.Static("/", "./public")

	log.Printf("🚀 Server starting on port %s\n", cfg.Port)
	log.Fatal(app.Listen(":" + cfg.Port))
}
