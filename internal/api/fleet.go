package api

import (
	"github.com/digitalizatodo/fleetflow/internal/db"
	"github.com/gofiber/fiber/v2"
)

type FleetHandler struct{}

func (h *FleetHandler) List(c *fiber.Ctx) error {
	tenantID := c.Locals("tenant_id").(int64)

rows, err := db.Pool.Query(c.Context(),
		`SELECT v.id, v.plate, v.brand, v.model, v.year, v.type, v.active, v.traccar_device_id,
		        COALESCE(g.lat,0), COALESCE(g.lng,0), COALESCE(g.speed,0), COALESCE(g.heading,0)
		 FROM vehicles v
		 LEFT JOIN LATERAL (
			 SELECT lat, lng, speed, heading FROM gps_positions
			 WHERE vehicle_id = v.id ORDER BY recorded_at DESC LIMIT 1
		 ) g ON true
		 WHERE v.tenant_id = $1 ORDER BY v.plate`,
		tenantID,
	)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "query failed"})
	}
	defer rows.Close()

	type vehicleRow struct {
		ID             int64   `json:"id"`
		Plate          string  `json:"plate"`
		Brand          string  `json:"brand"`
		Model          string  `json:"model"`
		Year           int     `json:"year"`
		Type           string  `json:"type"`
		Active         bool    `json:"active"`
		TraccarDeviceID *int64 `json:"traccar_device_id"`
		Lat            float64 `json:"lat"`
		Lng            float64 `json:"lng"`
		Speed          float64 `json:"speed"`
		Heading        float64 `json:"heading"`
	}

	var vehicles []vehicleRow
	for rows.Next() {
		var v vehicleRow
		if err := rows.Scan(&v.ID, &v.Plate, &v.Brand, &v.Model, &v.Year, &v.Type, &v.Active, &v.TraccarDeviceID, &v.Lat, &v.Lng, &v.Speed, &v.Heading); err != nil {
			continue
		}
		vehicles = append(vehicles, v)
	}

	return c.JSON(vehicles)
}

func (h *FleetHandler) Get(c *fiber.Ctx) error {
	tenantID := c.Locals("tenant_id").(int64)
	vehicleID := c.Params("vehicleId")

	var v struct {
		ID     int64  `json:"id"`
		Plate  string `json:"plate"`
		Brand  string `json:"brand"`
		Model  string `json:"model"`
		Year   int    `json:"year"`
		Type   string `json:"type"`
		Active bool   `json:"active"`
	}

	err := db.Pool.QueryRow(c.Context(),
		`SELECT id, plate, brand, model, year, type, active FROM vehicles
		 WHERE id = $1 AND tenant_id = $2`,
		vehicleID, tenantID,
	).Scan(&v.ID, &v.Plate, &v.Brand, &v.Model, &v.Year, &v.Type, &v.Active)
	if err != nil {
		return c.Status(404).JSON(fiber.Map{"error": "vehicle not found"})
	}

	return c.JSON(v)
}
