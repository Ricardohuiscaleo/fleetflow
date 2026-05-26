package ws

import (
	"log"

	"github.com/gofiber/contrib/websocket"
)

func HandleLive(c *websocket.Conn) {
	defer c.Close()

	_, tenantID, role, ok := JWTFromQuery(c, GlobalHub.JWTSecret)
	if !ok || role != "admin" {
		log.Printf("ws live auth fail: role=%s ok=%v", role, ok)
		return
	}

	log.Printf("ws live connected: tenant=%d", tenantID)

	GlobalHub.SubscribeLive(tenantID, c)
	defer GlobalHub.UnsubscribeLive(tenantID, c)

	for {
		_, _, err := c.ReadMessage()
		if err != nil {
			log.Printf("ws live disconnect tenant=%d: %v", tenantID, err)
			break
		}
	}
}
