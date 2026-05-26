package api

import (
	"github.com/digitalizatodo/fleetflow/internal/db"
	"github.com/gofiber/fiber/v2"
)

type SuppliesHandler struct{}

func (h *SuppliesHandler) List(c *fiber.Ctx) error {
	tenantID := c.Locals("tenant_id").(int64)

	rows, err := db.Pool.Query(c.Context(),
		`SELECT s.id, s.vehicle_id, v.plate, s.name, s.qty, s.min_qty, s.unit
		 FROM supplies s
		 JOIN vehicles v ON v.id = s.vehicle_id
		 WHERE s.tenant_id = $1
		 ORDER BY v.plate, s.name`,
		tenantID,
	)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "query failed"})
	}
	defer rows.Close()

	type supplyRow struct {
		ID        int64  `json:"id"`
		VehicleID int64  `json:"vehicle_id"`
		Plate     string `json:"plate"`
		Name      string `json:"name"`
		Qty       int    `json:"qty"`
		MinQty    int    `json:"min_qty"`
		Unit      string `json:"unit"`
	}

	var list []supplyRow
	for rows.Next() {
		var s supplyRow
		if err := rows.Scan(&s.ID, &s.VehicleID, &s.Plate, &s.Name, &s.Qty, &s.MinQty, &s.Unit); err != nil {
			continue
		}
		list = append(list, s)
	}

	return c.JSON(list)
}

func (h *SuppliesHandler) Create(c *fiber.Ctx) error {
	tenantID := c.Locals("tenant_id").(int64)

	var req struct {
		VehicleID int64  `json:"vehicle_id"`
		Name      string `json:"name"`
		Qty       int    `json:"qty"`
		MinQty    int    `json:"min_qty"`
		Unit      string `json:"unit"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "invalid body"})
	}

	_, err := db.Pool.Exec(c.Context(),
		`INSERT INTO supplies (tenant_id, vehicle_id, name, qty, min_qty, unit)
		 VALUES ($1, $2, $3, $4, $5, $6)`,
		tenantID, req.VehicleID, req.Name, req.Qty, req.MinQty, req.Unit,
	)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "insert failed"})
	}

	return c.Status(201).JSON(fiber.Map{"ok": true})
}

func (h *SuppliesHandler) UpdateQty(c *fiber.Ctx) error {
	tenantID := c.Locals("tenant_id").(int64)
	id := c.Params("id")

	var req struct {
		Qty int `json:"qty"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "invalid body"})
	}

	_, err := db.Pool.Exec(c.Context(),
		`UPDATE supplies SET qty = $1 WHERE id = $2 AND tenant_id = $3`,
		req.Qty, id, tenantID,
	)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "update failed"})
	}

	return c.JSON(fiber.Map{"ok": true})
}

func (h *SuppliesHandler) LowStock(c *fiber.Ctx) error {
	tenantID := c.Locals("tenant_id").(int64)

	rows, err := db.Pool.Query(c.Context(),
		`SELECT s.id, v.plate, s.name, s.qty, s.min_qty, s.unit
		 FROM supplies s
		 JOIN vehicles v ON v.id = s.vehicle_id
		 WHERE s.tenant_id = $1 AND s.qty <= s.min_qty
		 ORDER BY (s.min_qty - s.qty) DESC`,
		tenantID,
	)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "query failed"})
	}
	defer rows.Close()

	type lowItem struct {
		ID     int64  `json:"id"`
		Plate  string `json:"plate"`
		Name   string `json:"name"`
		Qty    int    `json:"qty"`
		MinQty int    `json:"min_qty"`
		Unit   string `json:"unit"`
	}

	var list []lowItem
	for rows.Next() {
		var s lowItem
		if err := rows.Scan(&s.ID, &s.Plate, &s.Name, &s.Qty, &s.MinQty, &s.Unit); err != nil {
			continue
		}
		list = append(list, s)
	}

	return c.JSON(list)
}
