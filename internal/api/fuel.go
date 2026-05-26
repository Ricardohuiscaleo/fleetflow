package api

import (
	"github.com/digitalizatodo/fleetflow/internal/db"
	"github.com/gofiber/fiber/v2"
)

type FuelHandler struct{}

func (h *FuelHandler) Create(c *fiber.Ctx) error {
	tenantID := c.Locals("tenant_id").(int64)
	userID := c.Locals("user_id").(int64)

	var req struct {
		VehicleID int64   `json:"vehicle_id"`
		Liters    float64 `json:"liters"`
		Amount    float64 `json:"amount"`
		Km        float64 `json:"km"`
		Station   string  `json:"station"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "invalid body"})
	}

	_, err := db.Pool.Exec(c.Context(),
		`INSERT INTO fuel_records (tenant_id, vehicle_id, user_id, liters, amount, km, station)
		 VALUES ($1, $2, $3, $4, $5, $6, $7)`,
		tenantID, req.VehicleID, userID, req.Liters, req.Amount, req.Km, req.Station,
	)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "insert failed"})
	}

	return c.Status(201).JSON(fiber.Map{"ok": true})
}

func (h *FuelHandler) ListByVehicle(c *fiber.Ctx) error {
	tenantID := c.Locals("tenant_id").(int64)
	vehicleID := c.Params("vehicleId")

	rows, err := db.Pool.Query(c.Context(),
		`SELECT id, liters, amount, km, station, created_at
		 FROM fuel_records
		 WHERE tenant_id = $1 AND vehicle_id = $2
		 ORDER BY created_at DESC LIMIT 100`,
		tenantID, vehicleID,
	)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "query failed"})
	}
	defer rows.Close()

	type record struct {
		ID        int64   `json:"id"`
		Liters    float64 `json:"liters"`
		Amount    float64 `json:"amount"`
		Km        float64 `json:"km"`
		Station   string  `json:"station"`
		CreatedAt string  `json:"created_at"`
	}

	var records []record
	for rows.Next() {
		var r record
		if err := rows.Scan(&r.ID, &r.Liters, &r.Amount, &r.Km, &r.Station, &r.CreatedAt); err != nil {
			continue
		}
		records = append(records, r)
	}

	return c.JSON(records)
}

func (h *FuelHandler) Summary(c *fiber.Ctx) error {
	tenantID := c.Locals("tenant_id").(int64)

	var total float64
	rows, err := db.Pool.Query(c.Context(),
		`SELECT COALESCE(SUM(liters),0), COALESCE(SUM(amount),0)
		 FROM fuel_records WHERE tenant_id = $1`,
		tenantID,
	)
	if err == nil {
		defer rows.Close()
		if rows.Next() {
			rows.Scan(&total)
		}
	}

	return c.JSON(fiber.Map{"total_liters": total})
}
