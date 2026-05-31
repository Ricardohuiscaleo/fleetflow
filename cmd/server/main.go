package main

import (
	"log"
	"os"
	"os/signal"

	"github.com/gofiber/contrib/websocket"
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/logger"

	"github.com/digitalizatodo/fleetflow/internal/api"
	"github.com/digitalizatodo/fleetflow/internal/config"
	"github.com/digitalizatodo/fleetflow/internal/db"
	"github.com/digitalizatodo/fleetflow/internal/middleware"
	"github.com/digitalizatodo/fleetflow/internal/traccar"
	"github.com/digitalizatodo/fleetflow/internal/ws"
	"github.com/joho/godotenv"
)

func main() {
	godotenv.Load()

	cfg := config.Load()
	db.Connect(cfg.DatabaseURL)
	defer db.Close()

	app := fiber.New(fiber.Config{
		BodyLimit: 50 * 1024 * 1024,
	})

	app.Use(cors.New(cors.Config{
		AllowOrigins:  "*",
		AllowHeaders:  "Origin, Content-Type, Accept, Authorization",
		AllowMethods:  "GET, POST, PUT, DELETE, PATCH",
	}))
	app.Use(logger.New())

	auth := middleware.AuthRequired(cfg.JWTSecret)
	adminOnly := middleware.RoleRequired("admin")
	ws.GlobalHub.JWTSecret = cfg.JWTSecret
	traccar.Init(cfg.TraccarURL, cfg.TraccarEmail, cfg.TraccarPassword)

	ah := &api.AuthHandler{Cfg: cfg}
	tracking := &api.TrackingHandler{}
	fleet := &api.FleetHandler{}
	checklists := &api.ChecklistHandler{}
	fuel := &api.FuelHandler{}
	maintenance := &api.MaintenanceHandler{}
	supplies := &api.SuppliesHandler{}
	position := &api.PositionHandler{}
	order := &api.OrderHandler{}
	assignment := &api.DriverAssignmentHandler{}

	app.Get("/health", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{"status": "ok"})
	})

	// Tracking público — sin auth
	app.Get("/api/tracking/:code", tracking.GetByCode)

	// Auth — multi-tenant por subdominio o parámetro
	app.Post("/api/auth/login", ah.Login)
	app.Post("/api/:tenant/auth/login", ah.Login)
	app.Post("/api/auth/register", ah.Register)

	// WebSocket — registrar ANTES del apiGroup para evitar conflicto
	app.Get("/api/ws/vehicle/:vehicleId", websocket.New(ws.HandleTracking))
	app.Get("/api/ws/gps", websocket.New(ws.HandleGPSIngest))
	app.Get("/api/ws/live", websocket.New(ws.HandleLive))

	// Autenticados — auth primero (setea tenant_id desde JWT), tenant resolver opcional
	apiGroup := app.Group("/api", auth, middleware.TenantResolver)
	apiGroup.Get("/me", ah.Me)

	// Flota
	apiGroup.Get("/fleet", adminOnly, fleet.List)
	apiGroup.Get("/fleet/:vehicleId", fleet.Get)
	apiGroup.Get("/tracking/vehicle/:vehicleId", tracking.GetByVehicle)

	// Checklists
	apiGroup.Get("/checklists", checklists.List)
	apiGroup.Post("/checklists", checklists.Create)

	// Combustible
	apiGroup.Get("/fuel/vehicle/:vehicleId", fuel.ListByVehicle)
	apiGroup.Post("/fuel", fuel.Create)
	apiGroup.Get("/fuel/summary", fuel.Summary)

	// Mantenimiento
	apiGroup.Get("/maintenance", maintenance.List)
	apiGroup.Post("/maintenance", adminOnly, maintenance.Create)
	apiGroup.Patch("/maintenance/:id/complete", maintenance.Complete)
	apiGroup.Get("/maintenance/upcoming", maintenance.Upcoming)

	// Insumos
	apiGroup.Get("/supplies", supplies.List)
	apiGroup.Post("/supplies", adminOnly, supplies.Create)
	apiGroup.Patch("/supplies/:id/qty", supplies.UpdateQty)
	apiGroup.Get("/supplies/low-stock", supplies.LowStock)

	// Posiciones GPS (desde driver mobile)
	apiGroup.Post("/position", position.Update)

	// Órdenes / Entregas
	apiGroup.Get("/orders", adminOnly, order.List)
	apiGroup.Get("/orders/active", adminOnly, order.ListActive)
	apiGroup.Post("/orders", adminOnly, order.Create)
	apiGroup.Get("/orders/:id", order.Get)
	apiGroup.Patch("/orders/:id", adminOnly, order.Update)
	apiGroup.Post("/orders/:id/pod", order.CompletePOD)
	apiGroup.Get("/driver/orders", order.ListByDriver)

	// Conductores + asignación
	apiGroup.Get("/drivers", adminOnly, assignment.ListDrivers)
	apiGroup.Get("/assignments", adminOnly, assignment.List)
	apiGroup.Get("/assignments/active", adminOnly, assignment.ListActive)
	apiGroup.Post("/assignments", adminOnly, assignment.Assign)
	apiGroup.Post("/assignments/:id/unassign", adminOnly, assignment.Unassign)

	// Seed Traccar devices from fleetflow vehicles (antes del catch-all)
	apiGroup.Post("/traccar/seed", adminOnly, traccar.SeedHandler)

	// Proxy a Traccar (autenticado via JWT + session Traccar interna)
	apiGroup.All("/traccar/*", traccar.Proxy)

	// Graceful shutdown
	go func() {
		sig := make(chan os.Signal, 1)
		signal.Notify(sig, os.Interrupt)
		<-sig
		log.Println("shutting down...")
		app.Shutdown()
	}()

	log.Printf("listening on :%s", cfg.Port)
	if err := app.Listen(":" + cfg.Port); err != nil {
		log.Fatalf("server: %v", err)
	}
}
