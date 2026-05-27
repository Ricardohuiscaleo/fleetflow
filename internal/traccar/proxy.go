package traccar

import (
	"encoding/base64"
	"io"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"
)

var (
	baseURL    string
	authHeader string
	hc         = &http.Client{Timeout: 10 * time.Second}
)

func Init(traccarURL, email, password string) {
	baseURL = strings.TrimRight(traccarURL, "/")
	token := base64.StdEncoding.EncodeToString([]byte(email + ":" + password))
	authHeader = "Basic " + token
}

func Proxy(c *fiber.Ctx) error {
	target := baseURL + "/api" + strings.TrimPrefix(c.Path(), "/api/traccar")
	if qs := string(c.Request().URI().QueryString()); len(qs) > 0 {
		target += "?" + string(qs)
	}

	body := c.Body()
	var req *http.Request
	var err error
	if len(body) > 0 {
		req, err = http.NewRequest(c.Method(), target, io.NopCloser(strings.NewReader(string(body))))
	} else {
		req, err = http.NewRequest(c.Method(), target, nil)
	}
	if err != nil {
		return c.Status(502).JSON(fiber.Map{"error": err.Error()})
	}
	req.Header.Set("Authorization", authHeader)
	if ct := string(c.Request().Header.ContentType()); ct != "" {
		req.Header.Set("Content-Type", ct)
	}

	resp, err := hc.Do(req)
	if err != nil {
		return c.Status(502).JSON(fiber.Map{"error": err.Error()})
	}
	defer resp.Body.Close()

	respBody, _ := io.ReadAll(resp.Body)
	if resp.StatusCode >= 400 {
		log.Printf("traccar proxy %s %s → %d: %s", c.Method(), target, resp.StatusCode, truncate(string(respBody), 200))
	}
	return c.Status(resp.StatusCode).Send(respBody)
}

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n]
}
