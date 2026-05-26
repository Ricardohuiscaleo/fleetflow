package api

import (
	"time"

	"github.com/digitalizatodo/fleetflow/internal/db"
	"github.com/gofiber/fiber/v2"
)

type MaintenanceHandler struct{}

func (h *MaintenanceHandler) List(c *fiber.Ctx) error {
	tenantID := c.Locals("tenant_id").(int64)

	rows, err := db.Pool.Query(c.Context(),
		`SELECT m.id, m.vehicle_id, v.plate, m.title, m.description, m.type,
		        m.due_km, m.due_date, m.completed_at, m.created_at
		 FROM maintenances m
		 JOIN vehicles v ON v.id = m.vehicle_id
		 WHERE m.tenant_id = $1
		 ORDER BY m.completed_at NULLS FIRST, m.due_date ASC`,
		tenantID,
	)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "query failed"})
	}
	defer rows.Close()

	type maintRow struct {
		ID          int64      `json:"id"`
		VehicleID   int64      `json:"vehicle_id"`
		Plate       string     `json:"plate"`
		Title       string     `json:"title"`
		Description string     `json:"description"`
		Type        string     `json:"type"`
		DueKm       float64    `json:"due_km"`
		DueDate     string     `json:"due_date"`
		CompletedAt *string    `json:"completed_at"`
		CreatedAt   string     `json:"created_at"`
	}

	var list []maintRow
	for rows.Next() {
		var m maintRow
		var dueDate time.Time
		var createdAt time.Time
		var completedAt *time.Time

		if err := rows.Scan(&m.ID, &m.VehicleID, &m.Plate, &m.Title, &m.Description, &m.Type,
			&m.DueKm, &dueDate, &completedAt, &createdAt); err != nil {
			continue
		}

		m.DueDate = dueDate.Format(time.RFC3339)
		m.CreatedAt = createdAt.Format(time.RFC3339)
		if completedAt != nil {
			s := completedAt.Format(time.RFC3339)
			m.CompletedAt = &s
		}

		list = append(list, m)
	}

	return c.JSON(list)
}

func (h *MaintenanceHandler) Create(c *fiber.Ctx) error {
	tenantID := c.Locals("tenant_id").(int64)

	var req struct {
		VehicleID   int64   `json:"vehicle_id"`
		Title       string  `json:"title"`
		Description string  `json:"description"`
		Type        string  `json:"type"`
		DueKm       float64 `json:"due_km"`
		DueDate     string  `json:"due_date"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "invalid body"})
	}

	_, err := db.Pool.Exec(c.Context(),
		`INSERT INTO maintenances (tenant_id, vehicle_id, title, description, type, due_km, due_date)
		 VALUES ($1, $2, $3, $4, $5, $6, $7::timestamptz)`,
		tenantID, req.VehicleID, req.Title, req.Description, req.Type, req.DueKm, req.DueDate,
	)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "insert failed"})
	}

	return c.Status(201).JSON(fiber.Map{"ok": true})
}

func (h *MaintenanceHandler) Complete(c *fiber.Ctx) error {
	tenantID := c.Locals("tenant_id").(int64)
	id := c.Params("id")

	_, err := db.Pool.Exec(c.Context(),
		`UPDATE maintenances SET completed_at = NOW()
		 WHERE id = $1 AND tenant_id = $2`,
		id, tenantID,
	)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "update failed"})
	}

	return c.JSON(fiber.Map{"ok": true})
}

func (h *MaintenanceHandler) Upcoming(c *fiber.Ctx) error {
	tenantID := c.Locals("tenant_id").(int64)

	rows, err := db.Pool.Query(c.Context(),
		`SELECT m.id, v.plate, m.title, m.due_date, m.due_km
		 FROM maintenances m
		 JOIN vehicles v ON v.id = m.vehicle_id
		 WHERE m.tenant_id = $1 AND m.completed_at IS NULL
		 ORDER BY m.due_date ASC LIMIT 20`,
		tenantID,
	)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "query failed"})
	}
	defer rows.Close()

	type item struct {
		ID      int64   `json:"id"`
		Plate   string  `json:"plate"`
		Title   string  `json:"title"`
		DueDate string  `json:"due_date"`
		DueKm   float64 `json:"due_km"`
	}

	var list []item
	for rows.Next() {
		var it item
		var dueDate time.Time
		if err := rows.Scan(&it.ID, &it.Plate, &it.Title, &dueDate, &it.DueKm); err != nil {
			continue
		}
		it.DueDate = dueDate.Format(time.RFC3339)
		list = append(list, it)
	}

	return c.JSON(list)
}
