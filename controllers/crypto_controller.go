package controllers

import (
	"crypto_hot_listing/models"
	"crypto_hot_listing/services"
	"time"

	"github.com/gofiber/fiber/v2"
)

// @Summary Get real-time crypto prices
// @Description Fetches live crypto prices (10 coins) and returns top 3 hot listings.
// @Tags Crypto
// @Produce json
// @Param group_by query string false "Filter by group (gainers, losers, all)" Enums(gainers, losers, all)  default(all)
// @Success 200 {object} models.Response
// @Router /crypto/prices [get]
func GetCryptoPrices(c *fiber.Ctx) error {
	groupBy := c.Query("group_by", "all")

	service := services.NewCryptoService()
	data, err := service.GetCryptoPrices()
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Failed to fetch crypto prices"})
	}

	filtered := service.FilterByGroup(data, groupBy)
	hot := service.GetHotListings(data)

	response := models.Response{
		Timestamp:   time.Now().Format(time.RFC3339),
		GroupBy:     groupBy,
		Data:        filtered,
		HotListings: hot,
	}

	return c.Status(200).JSON(response)
}
