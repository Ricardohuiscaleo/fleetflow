package ws

import (
	"log"
	"strconv"

	"github.com/gofiber/contrib/websocket"
)

func HandleTracking(c *websocket.Conn) {
	defer c.Close()

	vid, err := strconv.ParseInt(c.Params("vehicleId"), 10, 64)
	if err != nil || vid == 0 {
		return
	}

	GlobalHub.Subscribe(vid, c)
	defer GlobalHub.Unsubscribe(vid, c)

	for {
		_, _, err := c.ReadMessage()
		if err != nil {
			log.Printf("ws vehicle=%d disconnected: %v", vid, err)
			break
		}
	}
}
