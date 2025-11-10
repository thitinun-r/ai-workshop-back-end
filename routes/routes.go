package routes

import (
	"github.com/gofiber/fiber/v2"
)

// SetupRoutes sets up all application routes
func SetupRoutes(app *fiber.App) {
	// API v1 routes
	api := app.Group("/api/v1")

	// Example user routes
	api.Get("/users", GetAllUsers)
	api.Get("/users/:id", GetUserByID)
	api.Post("/users", CreateUser)
	api.Put("/users/:id", UpdateUser)
	api.Delete("/users/:id", DeleteUser)
}

// Handlers (these would typically be in handlers package)
func GetAllUsers(c *fiber.Ctx) error {
	return c.JSON(fiber.Map{
		"message": "Get all users",
	})
}

func GetUserByID(c *fiber.Ctx) error {
	id := c.Params("id")
	return c.JSON(fiber.Map{
		"message": "Get user with ID: " + id,
	})
}

func CreateUser(c *fiber.Ctx) error {
	return c.Status(fiber.StatusCreated).JSON(fiber.Map{
		"message": "User created",
	})
}

func UpdateUser(c *fiber.Ctx) error {
	id := c.Params("id")
	return c.JSON(fiber.Map{
		"message": "User with ID: " + id + " updated",
	})
}

func DeleteUser(c *fiber.Ctx) error {
	id := c.Params("id")
	return c.Status(fiber.StatusNoContent).JSON(fiber.Map{
		"message": "User with ID: " + id + " deleted",
	})
}
