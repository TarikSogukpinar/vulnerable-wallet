package main

import (
	"log"
	"vulnerable-wallet/database"
	"vulnerable-wallet/handlers"

	"github.com/gofiber/fiber/v2"
)

// --- MIDDLEWARE (Fake Auth) ---
func AuthMiddleware(c *fiber.Ctx) error {
	// Gets User ID from Header but doesn't use it for authorization checks (creating the vulnerability)
	userID := c.Get("X-User-ID")
	if userID == "" {
		return c.Status(401).JSON(fiber.Map{"error": "Login required"})
	}
	c.Locals("user_id", userID)
	return c.Next()
}

func main() {
	database.Connect()

	app := fiber.New()

	api := app.Group("/api/v1", AuthMiddleware)

	// Route Definitions
	api.Get("/wallet/:id", handlers.GetWallet)             // IDOR Read
	api.Get("/transactions/:id", handlers.GetTransactions) // IDOR List
	api.Post("/transfer", handlers.Transfer)               // IDOR Write + Race Condition
	api.Put("/user/:id", handlers.UpdateUser)              // Mass Assignment

	log.Fatal(app.Listen(":3000"))
}
