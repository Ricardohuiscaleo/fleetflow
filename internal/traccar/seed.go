package traccar

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"

	"github.com/digitalizatodo/fleetflow/internal/db"
	"github.com/gofiber/fiber/v2"
)

type TraccarDevice struct {
	ID       int64  `json:"id"`
	Name     string `json:"name"`
	UniqueID string `json:"uniqueId"`
}

func SeedHandler(c *fiber.Ctx) error {
	if err := ensureSession(); err != nil {
		return c.Status(502).JSON(fiber.Map{"error": "traccar auth fail"})
	}

	tenantID := c.Locals("tenant_id").(int64)

	rows, err := db.Pool.Query(c.Context(),
		`SELECT id, plate FROM vehicles WHERE tenant_id = $1 AND active = true ORDER BY id`,
		tenantID,
	)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	defer rows.Close()

	type vehicle struct {
		ID    int64
		Plate string
	}
	var vehicles []vehicle
	for rows.Next() {
		var v vehicle
		if err := rows.Scan(&v.ID, &v.Plate); err != nil {
			continue
		}
		vehicles = append(vehicles, v)
	}

	var created []TraccarDevice
	for _, v := range vehicles {
		body := map[string]string{
			"name":     v.Plate,
			"uniqueId": fmt.Sprintf("fleetflow-%d", v.ID),
		}
		b, _ := json.Marshal(body)
		req, err := http.NewRequest("POST", baseURL+"/api/devices", bytes.NewReader(b))
		if err != nil {
			continue
		}
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Cookie", "JSESSIONID="+sessionID)

		resp, err := hc.Do(req)
		if err != nil {
			continue
		}
		defer resp.Body.Close()

		if resp.StatusCode == 200 {
			var dev TraccarDevice
			if json.NewDecoder(resp.Body).Decode(&dev) == nil {
				db.Pool.Exec(c.Context(),
					`UPDATE vehicles SET traccar_device_id = $1 WHERE id = $2`,
					dev.ID, v.ID,
				)
				created = append(created, dev)
			}
		} else {
			body, _ := io.ReadAll(resp.Body)
			// if 409 (duplicate), try to find existing device
			if resp.StatusCode == 409 {
				found := findExistingDevice(v.Plate)
				if found != nil {
					db.Pool.Exec(c.Context(),
						`UPDATE vehicles SET traccar_device_id = $1 WHERE id = $2`,
						found.ID, v.ID,
					)
					created = append(created, *found)
				}
			} else {
				fmt.Printf("traccar create device fail %s: %s\n", v.Plate, string(body))
			}
		}
	}

	return c.JSON(fiber.Map{"created": len(created), "devices": created})
}

func findExistingDevice(plate string) *TraccarDevice {
	req, _ := http.NewRequest("GET", baseURL+"/api/devices", nil)
	req.Header.Set("Cookie", "JSESSIONID="+sessionID)
	resp, err := hc.Do(req)
	if err != nil {
		return nil
	}
	defer resp.Body.Close()

	var devices []TraccarDevice
	if json.NewDecoder(resp.Body).Decode(&devices) != nil {
		return nil
	}
	for _, d := range devices {
		if strings.EqualFold(d.Name, plate) {
			return &d
		}
	}
	return nil
}
