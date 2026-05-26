package api

import (
	"time"

	"github.com/digitalizatodo/fleetflow/internal/config"
	"github.com/digitalizatodo/fleetflow/internal/db"
	"github.com/gofiber/fiber/v2"
	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

type AuthHandler struct {
	Cfg *config.Config
}

type loginReq struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

func (h *AuthHandler) Login(c *fiber.Ctx) error {
	var req loginReq
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "invalid body"})
	}

	tenant := c.Params("tenant")
	var userID, tenantID int64
	var passwordHash, role string

	query := `SELECT u.id, u.tenant_id, u.password_hash, u.role
		 FROM users u WHERE u.email = $1`
	args := []any{req.Email}

	if tenant != "" {
		query += ` AND EXISTS (SELECT 1 FROM tenants t WHERE t.id = u.tenant_id AND t.slug = $2)`
		args = append(args, tenant)
	}

	err := db.Pool.QueryRow(c.Context(), query, args...).Scan(&userID, &tenantID, &passwordHash, &role)
	if err != nil {
		return c.Status(401).JSON(fiber.Map{"error": "invalid credentials"})
	}

	if bcrypt.CompareHashAndPassword([]byte(passwordHash), []byte(req.Password)) != nil {
		return c.Status(401).JSON(fiber.Map{"error": "invalid credentials"})
	}

	token, err := h.generateToken(userID, tenantID, role)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "token generation failed"})
	}

	return c.JSON(fiber.Map{"token": token, "role": role, "tenant_id": tenantID})
}

func (h *AuthHandler) Register(c *fiber.Ctx) error {
	var req struct {
		Email    string `json:"email"`
		Password string `json:"password"`
		Name     string `json:"name"`
		Phone    string `json:"phone"`
		Company  string `json:"company"`
		Slug     string `json:"slug"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "invalid body"})
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "password hash failed"})
	}

	tx, err := db.Pool.Begin(c.Context())
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "tx failed"})
	}
	defer tx.Rollback(c.Context())

	var tenantID int64
	err = tx.QueryRow(c.Context(),
		`INSERT INTO tenants (slug, name) VALUES ($1, $2) RETURNING id`,
		req.Slug, req.Company,
	).Scan(&tenantID)
	if err != nil {
		return c.Status(409).JSON(fiber.Map{"error": "slug taken"})
	}

	_, err = tx.Exec(c.Context(),
		`INSERT INTO users (tenant_id, email, password_hash, name, phone, role)
		 VALUES ($1, $2, $3, $4, $5, 'admin')`,
		tenantID, req.Email, string(hash), req.Name, req.Phone,
	)
	if err != nil {
		return c.Status(409).JSON(fiber.Map{"error": "email exists"})
	}

	if err := tx.Commit(c.Context()); err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "commit failed"})
	}

	token, err := h.generateToken(0, tenantID, "admin")
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "token failed"})
	}

	return c.Status(201).JSON(fiber.Map{"token": token, "role": "admin"})
}

func (h *AuthHandler) Me(c *fiber.Ctx) error {
	userID := c.Locals("user_id").(int64)
	tenantID := c.Locals("tenant_id").(int64)

	var user struct {
		ID    int64  `json:"id"`
		Email string `json:"email"`
		Name  string `json:"name"`
		Role  string `json:"role"`
		Phone string `json:"phone"`
	}

	_ = db.Pool.QueryRow(c.Context(),
		`SELECT id, email, name, role, COALESCE(phone,'') FROM users WHERE id = $1`,
		userID,
	).Scan(&user.ID, &user.Email, &user.Name, &user.Role, &user.Phone)

	userData := fiber.Map{
		"id":    user.ID,
		"email": user.Email,
		"name":  user.Name,
		"role":  user.Role,
		"phone": user.Phone,
	}

	if user.Role == "driver" {
		rows, _ := db.Pool.Query(c.Context(),
			`SELECT id, plate, brand, model FROM vehicles WHERE tenant_id = $1 AND active = true ORDER BY plate`,
			tenantID,
		)
		if rows != nil {
			defer rows.Close()
			type vehicleOpt struct {
				ID    int64  `json:"id"`
				Plate string `json:"plate"`
				Brand string `json:"brand"`
				Model string `json:"model"`
			}
			var opts []vehicleOpt
			for rows.Next() {
				var v vehicleOpt
				rows.Scan(&v.ID, &v.Plate, &v.Brand, &v.Model)
				opts = append(opts, v)
			}
			userData["vehicles"] = opts
		}
	}

	return c.JSON(userData)
}

func (h *AuthHandler) generateToken(userID, tenantID int64, role string) (string, error) {
	claims := jwt.MapClaims{
		"user_id":   userID,
		"tenant_id": tenantID,
		"role":      role,
		"exp":       time.Now().Add(time.Duration(h.Cfg.JWTExpiry) * time.Second).Unix(),
	}
	return jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString([]byte(h.Cfg.JWTSecret))
}
