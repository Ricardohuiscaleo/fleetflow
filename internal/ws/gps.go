package ws

import (
	"context"
	"encoding/json"
	"log"
	"time"

	"github.com/digitalizatodo/fleetflow/internal/db"
	"github.com/gofiber/contrib/websocket"
)

type gpsMessage struct {
	Type      string  `json:"type"`
	VehicleID int64   `json:"vehicle_id"`
	Lat       float64 `json:"lat"`
	Lng       float64 `json:"lng"`
	Speed     float64 `json:"speed"`
	Heading   float64 `json:"heading"`
}

func HandleGPSIngest(c *websocket.Conn) {
	defer c.Close()

	userID, tenantID, role, ok := JWTFromQuery(c, GlobalHub.JWTSecret)
	if !ok || role != "driver" {
		log.Printf("ws gps auth fail: role=%s ok=%v", role, ok)
		return
	}

	log.Printf("ws gps connected: user=%d tenant=%d", userID, tenantID)

	plateCache := make(map[int64]string)

	for {
		_, msgBytes, err := c.ReadMessage()
		if err != nil {
			log.Printf("ws gps disconnect: user=%d err=%v", userID, err)
			break
		}

		var msg gpsMessage
		if err := json.Unmarshal(msgBytes, &msg); err != nil {
			log.Printf("ws gps bad json: %v", err)
			continue
		}

		if msg.Type != "position" || msg.VehicleID == 0 {
			continue
		}

		now := time.Now().UTC()
		recordedAt := now.Format(time.RFC3339Nano)

		_, err = db.Pool.Exec(context.Background(),
			`INSERT INTO gps_positions (vehicle_id, lat, lng, speed, heading, recorded_at)
			 VALUES ($1, $2, $3, $4, $5, $6)`,
			msg.VehicleID, msg.Lat, msg.Lng, msg.Speed, msg.Heading, now,
		)
		if err != nil {
			log.Printf("ws gps db insert: %v", err)
			continue
		}

		plate, ok := plateCache[msg.VehicleID]
		if !ok {
			db.Pool.QueryRow(context.Background(),
				`SELECT plate FROM vehicles WHERE id = $1`, msg.VehicleID,
			).Scan(&plate)
			plateCache[msg.VehicleID] = plate
		}

		upd := PositionUpdate{
			VehicleID:  msg.VehicleID,
			Plate:      plate,
			Lat:        msg.Lat,
			Lng:        msg.Lng,
			Speed:      msg.Speed,
			Heading:    msg.Heading,
			RecordedAt: recordedAt,
		}

		GlobalHub.Broadcast(msg.VehicleID, upd)
		GlobalHub.BroadcastLive(tenantID, LiveUpdate{
			PositionUpdate: upd,
			TenantID:       tenantID,
		})
	}
}
