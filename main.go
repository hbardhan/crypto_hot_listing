package main

import (
	"crypto_hot_listing/cache"
	"crypto_hot_listing/routes"
	"crypto_hot_listing/services"
	"crypto_hot_listing/websocket"
	"log"
	"time"

	ws "github.com/gofiber/contrib/websocket"
	"github.com/gofiber/fiber/v2"
)

func main() {
	app := fiber.New()

	// Register normal REST routes
	routes.RegisterRoutes(app)

	// Initialize WebSocket Hub
	hub := websocket.NewHub()
	go hub.Run()

	// WebSocket route
	app.Get("/ws/crypto", ws.New(func(c *ws.Conn) {
		hub.Add <- c
		defer func() { hub.Remove <- c }()
		for {
			if _, _, err := c.ReadMessage(); err != nil {
				break
			}
		}
	}))

	// Background: fetch crypto data every 15s and broadcast
	service := services.NewCryptoService()
	go func() {
		for {
			data, err := service.GetCryptoPrices()
			if err != nil {
				log.Println("⚠️ Error fetching data:", err)
				time.Sleep(15 * time.Second)
				continue
			}
			cache.Update(data)
			hub.SendData()
			log.Println("🔄 Broadcasted new crypto prices at", time.Now().Format(time.Kitchen))
			time.Sleep(15 * time.Second)
		}
	}()

	log.Println("🚀 Server running on http://localhost:8080")
	log.Println("📡 WebSocket at ws://localhost:8080/ws/crypto")
	app.Listen(":8080")
}
