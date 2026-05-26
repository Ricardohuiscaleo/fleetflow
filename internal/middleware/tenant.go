package middleware

import (
	"github.com/digitalizatodo/fleetflow/internal/db"
	"github.com/gofiber/fiber/v2"
)

func TenantResolver(c *fiber.Ctx) error {
	// Already resolved from JWT
	if id, ok := c.Locals("tenant_id").(int64); ok && id > 0 {
		return c.Next()
	}

	slug := c.Hostname()
	domain := c.Hostname()

	var tenantID int64
	err := db.Pool.QueryRow(c.Context(),
		`SELECT id FROM tenants WHERE slug = $1 OR $2 LIKE CONCAT('%', slug, '.track.digitalizatodo.cl')`,
		slug, domain,
	).Scan(&tenantID)
	if err != nil {
		return c.Status(404).JSON(fiber.Map{"error": "tenant not found"})
	}

	c.Locals("tenant_id", tenantID)
	return c.Next()
}

func GetTenantID(c *fiber.Ctx) int64 {
	if id, ok := c.Locals("tenant_id").(int64); ok {
		return id
	}
	return 0
}
