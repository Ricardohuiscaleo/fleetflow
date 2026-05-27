package traccar

import (
	"bytes"
	"io"
	"log"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"github.com/gofiber/fiber/v2"
)

var (
	baseURL   string
	authEmail string
	authPass  string
	sessionID string
	mu        sync.Mutex
	lastAuth  time.Time
	hc        = &http.Client{Timeout: 10 * time.Second}
)

func Init(traccarURL, email, password string) {
	baseURL = strings.TrimRight(traccarURL, "/")
	authEmail = email
	authPass = password
}

func ensureSession() error {
	mu.Lock()
	defer mu.Unlock()

	if sessionID != "" && time.Since(lastAuth) < 30*time.Minute {
		return nil
	}

	form := url.Values{"email": {authEmail}, "password": {authPass}}
	req, err := http.NewRequest("POST", baseURL+"/api/session", strings.NewReader(form.Encode()))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	resp, err := hc.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	for _, c := range resp.Cookies() {
		if c.Name == "JSESSIONID" {
			sessionID = c.Value
			lastAuth = time.Now()
			log.Printf("traccar session: %s", sessionID[:8]+"...")
			return nil
		}
	}

	body, _ := io.ReadAll(resp.Body)
	log.Printf("traccar auth fail (%d): %s", resp.StatusCode, string(body))
	return nil
}

func Proxy(c *fiber.Ctx) error {
	if err := ensureSession(); err != nil {
		return c.Status(502).JSON(fiber.Map{"error": "traccar unavailable"})
	}

	target := baseURL + "/api" + strings.TrimPrefix(c.Path(), "/api/traccar")
	if qs := string(c.Request().URI().QueryString()); len(qs) > 0 {
		target += "?" + string(qs)
	}

	body, _ := io.ReadAll(bytes.NewReader(c.Body()))
	var req *http.Request
	if len(body) > 0 {
		req, err = http.NewRequest(c.Method(), target, bytes.NewReader(body))
	} else {
		req, err = http.NewRequest(c.Method(), target, nil)
	}
	if err != nil {
		return c.Status(502).JSON(fiber.Map{"error": err.Error()})
	}
	req.Header.Set("Cookie", "JSESSIONID="+sessionID)
	if ct := string(c.Request().Header.ContentType()); ct != "" {
		req.Header.Set("Content-Type", ct)
	}

	log.Printf("proxy: %s %s", c.Method(), target)

	resp, err := hc.Do(req)
	if err != nil {
		return c.Status(502).JSON(fiber.Map{"error": err.Error()})
	}
	defer resp.Body.Close()

	for k, v := range resp.Header {
		lk := strings.ToLower(k)
		if lk == "set-cookie" || lk == "content-length" {
			continue
		}
		for _, vv := range v {
			c.Set(k, vv)
		}
	}

	respBody, _ := io.ReadAll(resp.Body)
	log.Printf("proxy: %d from %s", resp.StatusCode, target)
	return c.Status(resp.StatusCode).Send(respBody)
}
