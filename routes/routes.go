package routes

import (
	"crypto_hot_listing/controllers"

	"github.com/gofiber/fiber/v2"
	
)

func RegisterRoutes(app *fiber.App) {
	api := app.Group("/api/v1")
	api.Get("/crypto/prices", controllers.GetCryptoPrices)
}
