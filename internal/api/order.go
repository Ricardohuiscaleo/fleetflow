package api

import (
	"time"

	"github.com/digitalizatodo/fleetflow/internal/db"
	"github.com/gofiber/fiber/v2"
)

type OrderHandler struct{}

type orderRow struct {
	ID             int64      `json:"id"`
	TenantID       int64      `json:"-"`
	VehicleID      *int64     `json:"vehicle_id"`
	DriverID       *int64     `json:"driver_id"`
	TrackingCodeID *int64     `json:"tracking_code_id,omitempty"`
	Status         string     `json:"status"`
	OriginLat      *float64   `json:"origin_lat"`
	OriginLng      *float64   `json:"origin_lng"`
	DestLat        *float64   `json:"dest_lat"`
	DestLng        *float64   `json:"dest_lng"`
	OriginAddress  *string    `json:"origin_address"`
	DestAddress    *string    `json:"dest_address"`
	ClientName     *string    `json:"client_name"`
	ClientPhone    *string    `json:"client_phone"`
	Notes          *string    `json:"notes"`
	PodSignature   *string    `json:"pod_signature"`
	PodPhoto       *string    `json:"pod_photo"`
	DeliveredAt    *time.Time `json:"delivered_at"`
	CreatedAt      time.Time  `json:"created_at"`
}

func scanOrder(scanner interface {
	Scan(dest ...any) error
}) (orderRow, error) {
	var o orderRow
	err := scanner.Scan(
		&o.ID, &o.TenantID, &o.VehicleID, &o.DriverID, &o.TrackingCodeID,
		&o.Status, &o.OriginLat, &o.OriginLng, &o.DestLat, &o.DestLng,
		&o.OriginAddress, &o.DestAddress, &o.ClientName, &o.ClientPhone,
		&o.Notes, &o.PodSignature, &o.PodPhoto, &o.DeliveredAt, &o.CreatedAt,
	)
	return o, err
}

func (h *OrderHandler) List(c *fiber.Ctx) error {
	tenantID := c.Locals("tenant_id").(int64)
	rows, err := db.Pool.Query(c.Context(),
		`SELECT * FROM orders WHERE tenant_id = $1 ORDER BY created_at DESC`, tenantID,
	)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "query failed"})
	}
	defer rows.Close()

	var orders []orderRow
	for rows.Next() {
		o, err := scanOrder(rows)
		if err != nil {
			continue
		}
		orders = append(orders, o)
	}
	return c.JSON(orders)
}

type createOrderInput struct {
	VehicleID     *int64  `json:"vehicle_id"`
	DriverID      *int64  `json:"driver_id"`
	OriginLat     *float64 `json:"origin_lat"`
	OriginLng     *float64 `json:"origin_lng"`
	DestLat       *float64 `json:"dest_lat"`
	DestLng       *float64 `json:"dest_lng"`
	OriginAddress *string `json:"origin_address"`
	DestAddress   *string `json:"dest_address"`
	ClientName    *string `json:"client_name"`
	ClientPhone   *string `json:"client_phone"`
	Notes         *string `json:"notes"`
}

func (h *OrderHandler) Create(c *fiber.Ctx) error {
	tenantID := c.Locals("tenant_id").(int64)

	var input createOrderInput
	if err := c.BodyParser(&input); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "invalid body"})
	}

	var o orderRow
	err := db.Pool.QueryRow(c.Context(),
		`INSERT INTO orders (tenant_id, vehicle_id, driver_id, origin_lat, origin_lng, dest_lat, dest_lng, origin_address, dest_address, client_name, client_phone, notes)
		 VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12)
		 RETURNING *`,
		tenantID, input.VehicleID, input.DriverID,
		input.OriginLat, input.OriginLng, input.DestLat, input.DestLng,
		input.OriginAddress, input.DestAddress, input.ClientName, input.ClientPhone, input.Notes,
	).Scan(
		&o.ID, &o.TenantID, &o.VehicleID, &o.DriverID, &o.TrackingCodeID,
		&o.Status, &o.OriginLat, &o.OriginLng, &o.DestLat, &o.DestLng,
		&o.OriginAddress, &o.DestAddress, &o.ClientName, &o.ClientPhone,
		&o.Notes, &o.PodSignature, &o.PodPhoto, &o.DeliveredAt, &o.CreatedAt,
	)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "insert failed"})
	}

	return c.Status(201).JSON(o)
}

func (h *OrderHandler) Get(c *fiber.Ctx) error {
	tenantID := c.Locals("tenant_id").(int64)
	id := c.Params("id")

	o, err := scanOrder(db.Pool.QueryRow(c.Context(),
		`SELECT * FROM orders WHERE id = $1 AND tenant_id = $2`, id, tenantID,
	))
	if err != nil {
		return c.Status(404).JSON(fiber.Map{"error": "not found"})
	}
	return c.JSON(o)
}

type updateOrderInput struct {
	Status        *string  `json:"status"`
	VehicleID     *int64   `json:"vehicle_id"`
	DriverID      *int64   `json:"driver_id"`
	OriginLat     *float64 `json:"origin_lat"`
	OriginLng     *float64 `json:"origin_lng"`
	DestLat       *float64 `json:"dest_lat"`
	DestLng       *float64 `json:"dest_lng"`
	OriginAddress *string  `json:"origin_address"`
	DestAddress   *string  `json:"dest_address"`
	ClientName    *string  `json:"client_name"`
	ClientPhone   *string  `json:"client_phone"`
	Notes         *string  `json:"notes"`
}

func (h *OrderHandler) Update(c *fiber.Ctx) error {
	tenantID := c.Locals("tenant_id").(int64)
	id := c.Params("id")

	var input updateOrderInput
	if err := c.BodyParser(&input); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "invalid body"})
	}

	o, err := scanOrder(db.Pool.QueryRow(c.Context(),
		`UPDATE orders SET
			status = COALESCE($3, status),
			vehicle_id = COALESCE($4, vehicle_id),
			driver_id = COALESCE($5, driver_id),
			origin_lat = COALESCE($6, origin_lat),
			origin_lng = COALESCE($7, origin_lng),
			dest_lat = COALESCE($8, dest_lat),
			dest_lng = COALESCE($9, dest_lng),
			origin_address = COALESCE($10, origin_address),
			dest_address = COALESCE($11, dest_address),
			client_name = COALESCE($12, client_name),
			client_phone = COALESCE($13, client_phone),
			notes = COALESCE($14, notes)
		 WHERE id = $1 AND tenant_id = $2
		 RETURNING *`,
		id, tenantID,
		input.Status, input.VehicleID, input.DriverID,
		input.OriginLat, input.OriginLng, input.DestLat, input.DestLng,
		input.OriginAddress, input.DestAddress, input.ClientName, input.ClientPhone, input.Notes,
	))
	if err != nil {
		return c.Status(404).JSON(fiber.Map{"error": "not found"})
	}
	return c.JSON(o)
}

type podInput struct {
	Status      string  `json:"status"`
	PodSignature *string `json:"pod_signature"`
	PodPhoto     *string `json:"pod_photo"`
}

func (h *OrderHandler) CompletePOD(c *fiber.Ctx) error {
	tenantID := c.Locals("tenant_id").(int64)
	id := c.Params("id")

	var input podInput
	if err := c.BodyParser(&input); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "invalid body"})
	}

	o, err := scanOrder(db.Pool.QueryRow(c.Context(),
		`UPDATE orders SET
			status = $3,
			pod_signature = COALESCE($4, pod_signature),
			pod_photo = COALESCE($5, pod_photo),
			delivered_at = CASE WHEN $3 = 'delivered' THEN NOW() ELSE delivered_at END
		 WHERE id = $1 AND tenant_id = $2
		 RETURNING *`,
		id, tenantID, input.Status, input.PodSignature, input.PodPhoto,
	))
	if err != nil {
		return c.Status(404).JSON(fiber.Map{"error": "not found"})
	}
	return c.JSON(o)
}

func (h *OrderHandler) ListByDriver(c *fiber.Ctx) error {
	userID := c.Locals("user_id").(int64)
	tenantID := c.Locals("tenant_id").(int64)

	rows, err := db.Pool.Query(c.Context(),
		`SELECT * FROM orders WHERE tenant_id = $1 AND driver_id = $2 ORDER BY created_at DESC`,
		tenantID, userID,
	)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "query failed"})
	}
	defer rows.Close()

	var orders []orderRow
	for rows.Next() {
		o, err := scanOrder(rows)
		if err != nil {
			continue
		}
		orders = append(orders, o)
	}
	return c.JSON(orders)
}

func (h *OrderHandler) ListActive(c *fiber.Ctx) error {
	tenantID := c.Locals("tenant_id").(int64)

	rows, err := db.Pool.Query(c.Context(),
		`SELECT * FROM orders WHERE tenant_id = $1 AND status NOT IN ('delivered','cancelled') ORDER BY created_at DESC`,
		tenantID,
	)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "query failed"})
	}
	defer rows.Close()

	var orders []orderRow
	for rows.Next() {
		o, err := scanOrder(rows)
		if err != nil {
			continue
		}
		orders = append(orders, o)
	}
	return c.JSON(orders)
}
