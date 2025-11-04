package main

import (
	"crypto_hot_listing/routes"
	"log"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/logger"

	_ "crypto_hot_listing/docs" // swagger docs

	swagger "github.com/gofiber/swagger"
)

// @title Crypto Real-Time Price API
// @version 1.0
// @description Fetch real-time crypto prices, filter by gainers/losers, and view top hot listings.
// @host localhost:8080
// @BasePath /api/v1
func main() {
	app := fiber.New()
	app.Use(logger.New())

	// Register routes
	routes.RegisterRoutes(app)

	// Swagger UI route
	app.Get("/swagger/*", swagger.HandlerDefault)

	log.Println("🚀 Server started on http://localhost:8080")
	log.Println("📘 Swagger available at http://localhost:8080/swagger/index.html")

	app.Listen(":8080")
}
