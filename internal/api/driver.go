package api

import (
	"github.com/digitalizatodo/fleetflow/internal/db"
	"github.com/gofiber/fiber/v2"
)

type DriverAssignmentHandler struct{}

type driverVehicleRow struct {
	ID         int64  `json:"id"`
	TenantID   int64  `json:"-"`
	DriverID   int64  `json:"driver_id"`
	VehicleID  int64  `json:"vehicle_id"`
	DriverName string `json:"driver_name,omitempty"`
	Plate      string `json:"plate,omitempty"`
	AssignedAt string `json:"assigned_at"`
	EndedAt    *string `json:"ended_at"`
}

type driverRow struct {
	ID    int64  `json:"id"`
	Name  string `json:"name"`
	Email string `json:"email"`
	Phone *string `json:"phone"`
}

func (h *DriverAssignmentHandler) ListDrivers(c *fiber.Ctx) error {
	tenantID := c.Locals("tenant_id").(int64)

	rows, err := db.Pool.Query(c.Context(),
		`SELECT id, name, email, phone FROM users WHERE tenant_id = $1 AND role = 'driver' ORDER BY name`,
		tenantID,
	)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "query failed"})
	}
	defer rows.Close()

	var drivers []driverRow
	for rows.Next() {
		var d driverRow
		if err := rows.Scan(&d.ID, &d.Name, &d.Email, &d.Phone); err != nil {
			continue
		}
		drivers = append(drivers, d)
	}
	return c.JSON(drivers)
}

func scanAssignment(scanner interface {
	Scan(dest ...any) error
}) (driverVehicleRow, error) {
	var a driverVehicleRow
	err := scanner.Scan(&a.ID, &a.TenantID, &a.DriverID, &a.VehicleID, &a.AssignedAt, &a.EndedAt)
	return a, err
}

func (h *DriverAssignmentHandler) List(c *fiber.Ctx) error {
	tenantID := c.Locals("tenant_id").(int64)

	rows, err := db.Pool.Query(c.Context(),
		`SELECT dv.id, dv.tenant_id, dv.driver_id, dv.vehicle_id, dv.assigned_at, dv.ended_at,
		        u.name AS driver_name, v.plate
		 FROM driver_vehicles dv
		 JOIN users u ON u.id = dv.driver_id
		 JOIN vehicles v ON v.id = dv.vehicle_id
		 WHERE dv.tenant_id = $1
		 ORDER BY dv.assigned_at DESC`,
		tenantID,
	)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "query failed"})
	}
	defer rows.Close()

	var result []driverVehicleRow
	for rows.Next() {
		var a driverVehicleRow
		if err := rows.Scan(&a.ID, &a.TenantID, &a.DriverID, &a.VehicleID,
			&a.AssignedAt, &a.EndedAt, &a.DriverName, &a.Plate); err != nil {
			continue
		}
		result = append(result, a)
	}
	return c.JSON(result)
}

func (h *DriverAssignmentHandler) ListActive(c *fiber.Ctx) error {
	tenantID := c.Locals("tenant_id").(int64)

	rows, err := db.Pool.Query(c.Context(),
		`SELECT dv.id, dv.tenant_id, dv.driver_id, dv.vehicle_id, dv.assigned_at, dv.ended_at,
		        u.name AS driver_name, v.plate
		 FROM driver_vehicles dv
		 JOIN users u ON u.id = dv.driver_id
		 JOIN vehicles v ON v.id = dv.vehicle_id
		 WHERE dv.tenant_id = $1 AND dv.ended_at IS NULL
		 ORDER BY dv.assigned_at DESC`,
		tenantID,
	)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "query failed"})
	}
	defer rows.Close()

	var result []driverVehicleRow
	for rows.Next() {
		var a driverVehicleRow
		if err := rows.Scan(&a.ID, &a.TenantID, &a.DriverID, &a.VehicleID,
			&a.AssignedAt, &a.EndedAt, &a.DriverName, &a.Plate); err != nil {
			continue
		}
		result = append(result, a)
	}
	return c.JSON(result)
}

type assignInput struct {
	DriverID  int64 `json:"driver_id"`
	VehicleID int64 `json:"vehicle_id"`
}

func (h *DriverAssignmentHandler) Assign(c *fiber.Ctx) error {
	tenantID := c.Locals("tenant_id").(int64)

	var input assignInput
	if err := c.BodyParser(&input); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "invalid body"})
	}

	var a driverVehicleRow
	err := db.Pool.QueryRow(c.Context(),
		`INSERT INTO driver_vehicles (tenant_id, driver_id, vehicle_id)
		 VALUES ($1, $2, $3)
		 ON CONFLICT (driver_id, vehicle_id) WHERE ended_at IS NULL DO NOTHING
		 RETURNING id, tenant_id, driver_id, vehicle_id, assigned_at, ended_at`,
		tenantID, input.DriverID, input.VehicleID,
	).Scan(&a.ID, &a.TenantID, &a.DriverID, &a.VehicleID, &a.AssignedAt, &a.EndedAt)
	if err != nil {
		return c.Status(409).JSON(fiber.Map{"error": "already assigned or conflict"})
	}
	return c.Status(201).JSON(a)
}

func (h *DriverAssignmentHandler) Unassign(c *fiber.Ctx) error {
	tenantID := c.Locals("tenant_id").(int64)
	id := c.Params("id")

	_, err := db.Pool.Exec(c.Context(),
		`UPDATE driver_vehicles SET ended_at = NOW()
		 WHERE id = $1 AND tenant_id = $2 AND ended_at IS NULL`,
		id, tenantID,
	)
	if err != nil {
		return c.Status(404).JSON(fiber.Map{"error": "not found"})
	}
	return c.JSON(fiber.Map{"ok": true})
}
