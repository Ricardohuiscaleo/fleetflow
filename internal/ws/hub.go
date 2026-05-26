package ws

import (
	"encoding/json"
	"log"
	"sync"
	"time"

	"github.com/gofiber/contrib/websocket"
)

type PositionUpdate struct {
	VehicleID  int64   `json:"vehicle_id"`
	Plate      string  `json:"plate,omitempty"`
	Lat        float64 `json:"lat"`
	Lng        float64 `json:"lng"`
	Speed      float64 `json:"speed"`
	Heading    float64 `json:"heading"`
	RecordedAt string  `json:"recorded_at"`
}

type Hub struct {
	mu        sync.RWMutex
	clients   map[int64]map[*websocket.Conn]bool
	live      map[int64]map[*websocket.Conn]bool
	JWTSecret string
}

var GlobalHub = &Hub{
	clients: make(map[int64]map[*websocket.Conn]bool),
	live:    make(map[int64]map[*websocket.Conn]bool),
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
		if len(h.clients[vehicleID]) == 0 {
			delete(h.clients, vehicleID)
		}
	}
}

func (h *Hub) SubscribeLive(tenantID int64, conn *websocket.Conn) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.live[tenantID] == nil {
		h.live[tenantID] = make(map[*websocket.Conn]bool)
	}
	h.live[tenantID][conn] = true
}

func (h *Hub) UnsubscribeLive(tenantID int64, conn *websocket.Conn) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.live[tenantID] != nil {
		delete(h.live[tenantID], conn)
		if len(h.live[tenantID]) == 0 {
			delete(h.live, tenantID)
		}
	}
}

func (h *Hub) Broadcast(vehicleID int64, msg PositionUpdate) {
	h.mu.RLock()
	subs := h.clients[vehicleID]
	conns := make([]*websocket.Conn, 0, len(subs))
	for c := range subs {
		conns = append(conns, c)
	}
	h.mu.RUnlock()

	data, err := json.Marshal(msg)
	if err != nil {
		log.Printf("ws marshal: %v", err)
		return
	}

	for _, conn := range conns {
		conn.SetWriteDeadline(time.Now().Add(3 * time.Second))
		if err := conn.WriteMessage(websocket.TextMessage, data); err != nil {
			log.Printf("ws write: %v", err)
			conn.Close()
			go h.Unsubscribe(vehicleID, conn)
		}
	}
}

type LiveUpdate struct {
	PositionUpdate
	TenantID int64 `json:"-"`
}

func (h *Hub) BroadcastLive(tenantID int64, msg LiveUpdate) {
	h.mu.RLock()
	subs := h.live[tenantID]
	conns := make([]*websocket.Conn, 0, len(subs))
	for c := range subs {
		conns = append(conns, c)
	}
	h.mu.RUnlock()

	data, err := json.Marshal(msg.PositionUpdate)
	if err != nil {
		log.Printf("ws marshal live: %v", err)
		return
	}

	for _, conn := range conns {
		conn.SetWriteDeadline(time.Now().Add(3 * time.Second))
		if err := conn.WriteMessage(websocket.TextMessage, data); err != nil {
			log.Printf("ws live write: %v", err)
			conn.Close()
			go h.UnsubscribeLive(tenantID, conn)
		}
	}
}
