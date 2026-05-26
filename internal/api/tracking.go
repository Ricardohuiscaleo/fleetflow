package api

import (
	"github.com/digitalizatodo/fleetflow/internal/db"
	"github.com/gofiber/fiber/v2"
)

type TrackingHandler struct{}

func (h *TrackingHandler) GetByCode(c *fiber.Ctx) error {
	code := c.Params("code")

	var v struct {
		ID    int64   `json:"vehicle_id"`
		Plate string  `json:"plate"`
		Lat   float64 `json:"lat"`
		Lng   float64 `json:"lng"`
		Speed float64 `json:"speed"`
		Brand string  `json:"brand"`
		Model string  `json:"model"`
	}

	err := db.Pool.QueryRow(c.Context(),
		`SELECT v.id, v.plate, g.lat, g.lng, g.speed, v.brand, v.model
		 FROM tracking_codes tc
		 JOIN vehicles v ON v.id = tc.vehicle_id
		 LEFT JOIN LATERAL (
			 SELECT lat, lng, speed FROM gps_positions
			 WHERE vehicle_id = v.id ORDER BY recorded_at DESC LIMIT 1
		 ) g ON true
		 WHERE tc.code = $1 AND tc.active = true`,
		code,
	).Scan(&v.ID, &v.Plate, &v.Lat, &v.Lng, &v.Speed, &v.Brand, &v.Model)
	if err != nil {
		return c.Status(404).JSON(fiber.Map{"error": "code not found"})
	}

	return c.JSON(v)
}

func (h *TrackingHandler) GetByVehicle(c *fiber.Ctx) error {
	vehicleID := c.Params("vehicleId")

	var lat, lng, speed float64
	err := db.Pool.QueryRow(c.Context(),
		`SELECT lat, lng, speed FROM gps_positions
		 WHERE vehicle_id = $1 ORDER BY recorded_at DESC LIMIT 1`,
		vehicleID,
	).Scan(&lat, &lng, &speed)
	if err != nil {
		return c.Status(404).JSON(fiber.Map{"error": "no position"})
	}

	return c.JSON(fiber.Map{"lat": lat, "lng": lng, "speed": speed})
}
