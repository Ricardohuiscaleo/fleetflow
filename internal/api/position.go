package api

import (
	"github.com/digitalizatodo/fleetflow/internal/db"
	"github.com/gofiber/fiber/v2"
)

type PositionHandler struct{}

type positionInput struct {
	VehicleID int64   `json:"vehicle_id"`
	Lat       float64 `json:"lat"`
	Lng       float64 `json:"lng"`
	Speed     float64 `json:"speed"`
	Heading   float64 `json:"heading"`
}

func (h *PositionHandler) Update(c *fiber.Ctx) error {
	var input positionInput
	if err := c.BodyParser(&input); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "invalid body"})
	}
	if input.VehicleID == 0 || input.Lat == 0 || input.Lng == 0 {
		return c.Status(400).JSON(fiber.Map{"error": "vehicle_id, lat, lng required"})
	}

	tenantID := c.Locals("tenant_id").(int64)

	_, err := db.Pool.Exec(c.Context(),
		`INSERT INTO gps_positions (vehicle_id, lat, lng, speed, heading)
		 SELECT $1, $2, $3, $4, $5
		 WHERE EXISTS (SELECT 1 FROM vehicles WHERE id = $1 AND tenant_id = $6)`,
		input.VehicleID, input.Lat, input.Lng, input.Speed, input.Heading, tenantID,
	)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "insert failed"})
	}

	return c.JSON(fiber.Map{"ok": true})
}
