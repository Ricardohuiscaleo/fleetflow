package api

import (
	"github.com/digitalizatodo/fleetflow/internal/db"
	"github.com/digitalizatodo/fleetflow/internal/models"
	"github.com/gofiber/fiber/v2"
)

type ChecklistHandler struct{}

func (h *ChecklistHandler) Create(c *fiber.Ctx) error {
	tenantID := c.Locals("tenant_id").(int64)
	userID := c.Locals("user_id").(int64)

	var req struct {
		VehicleID int64                `json:"vehicle_id"`
		Type      string               `json:"type"`
		Items     []models.ChecklistItem `json:"items"`
		Notes     string               `json:"notes"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "invalid body"})
	}

	_, err := db.Pool.Exec(c.Context(),
		`INSERT INTO checklists (tenant_id, vehicle_id, user_id, type, items, notes)
		 VALUES ($1, $2, $3, $4, $5::jsonb, $6)`,
		tenantID, req.VehicleID, userID, req.Type, req.Items, req.Notes,
	)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "insert failed"})
	}

	return c.Status(201).JSON(fiber.Map{"ok": true})
}

func (h *ChecklistHandler) List(c *fiber.Ctx) error {
	tenantID := c.Locals("tenant_id").(int64)
	vehicleID := c.Query("vehicle_id")

	rows, err := db.Pool.Query(c.Context(),
		`SELECT id, tenant_id, vehicle_id, user_id, type, items, notes, created_at
		 FROM checklists WHERE tenant_id = $1 AND ($2 = '' OR vehicle_id = $2::bigint)
		 ORDER BY created_at DESC LIMIT 50`,
		tenantID, vehicleID,
	)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "query failed"})
	}
	defer rows.Close()

	var list []models.Checklist
	for rows.Next() {
		var cl models.Checklist
		if err := rows.Scan(&cl.ID, &cl.TenantID, &cl.VehicleID, &cl.UserID, &cl.Type, &cl.Items, &cl.Notes, &cl.CreatedAt); err != nil {
			continue
		}
		list = append(list, cl)
	}

	return c.JSON(list)
}
