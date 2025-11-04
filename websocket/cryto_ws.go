package websocket

import (
	"crypto_hot_listing/cache"
	"encoding/json"
	"log"

	"github.com/gofiber/contrib/websocket"
)

// WebSocketHub manages connected WebSocket clients and broadcasts updates
type WebSocketHub struct {
	Clients   map[*websocket.Conn]bool
	Add       chan *websocket.Conn
	Remove    chan *websocket.Conn
	Broadcast chan []byte
}

func NewHub() *WebSocketHub {
	return &WebSocketHub{
		Clients:   make(map[*websocket.Conn]bool),
		Add:       make(chan *websocket.Conn),
		Remove:    make(chan *websocket.Conn),
		Broadcast: make(chan []byte),
	}
}

// Run listens for add/remove/broadcast events
func (h *WebSocketHub) Run() {
	for {
		select {
		case conn := <-h.Add:
			h.Clients[conn] = true
			log.Println("✅ New WebSocket client connected")

		case conn := <-h.Remove:
			delete(h.Clients, conn)
			conn.Close()
			log.Println("❌ WebSocket client disconnected")

		case msg := <-h.Broadcast:
			for conn := range h.Clients {
				if err := conn.WriteMessage(websocket.TextMessage, msg); err != nil {
					log.Println("❌ WebSocket send error:", err)
					conn.Close()
					delete(h.Clients, conn)
				}
			}
		}
	}
}

// SendData broadcasts latest crypto data to all connected clients
func (h *WebSocketHub) SendData() {
	data, _ := cache.Get()
	jsonData, _ := json.Marshal(data)
	h.Broadcast <- jsonData
}
