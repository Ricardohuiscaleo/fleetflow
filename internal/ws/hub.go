package ws

import (
	"encoding/json"
	"log"
	"sync"

	"github.com/gofiber/contrib/websocket"
)

type PositionUpdate struct {
	VehicleID int64   `json:"vehicle_id"`
	Lat       float64 `json:"lat"`
	Lng       float64 `json:"lng"`
	Speed     float64 `json:"speed"`
	Heading   float64 `json:"heading"`
}

type Hub struct {
	mu      sync.RWMutex
	clients map[int64]map[*websocket.Conn]bool
}

var GlobalHub = &Hub{
	clients: make(map[int64]map[*websocket.Conn]bool),
}

func (h *Hub) Subscribe(vehicleID int64, conn *websocket.Conn) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.clients[vehicleID] == nil {
		h.clients[vehicleID] = make(map[*websocket.Conn]bool)
	}
	h.clients[vehicleID][conn] = true
}

func (h *Hub) Unsubscribe(vehicleID int64, conn *websocket.Conn) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.clients[vehicleID] != nil {
		delete(h.clients[vehicleID], conn)
	}
}

func (h *Hub) Broadcast(vehicleID int64, msg PositionUpdate) {
	h.mu.RLock()
	defer h.mu.RUnlock()

	data, err := json.Marshal(msg)
	if err != nil {
		log.Printf("ws marshal: %v", err)
		return
	}

	for conn := range h.clients[vehicleID] {
		if err := conn.WriteMessage(websocket.TextMessage, data); err != nil {
			log.Printf("ws write: %v", err)
			conn.Close()
			go h.Unsubscribe(vehicleID, conn)
		}
	}
}
