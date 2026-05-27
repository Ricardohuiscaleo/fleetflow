package config

import (
	"os"
	"strconv"
)

type Config struct {
	Port            string
	DatabaseURL     string
	JWTSecret       string
	JWTExpiry       int
	S3Key           string
	S3Secret        string
	S3Region        string
	S3Bucket        string
	TraccarURL      string
	TraccarEmail    string
	TraccarPassword string
}

func Load() *Config {
	expiry, _ := strconv.Atoi(getEnv("JWT_EXPIRY", "86400"))
	return &Config{
		Port:        getEnv("PORT", "8080"),
		DatabaseURL: getEnv("DATABASE_URL", "postgres://postgres:password@localhost:5432/fleetflow"),
		JWTSecret:   getEnv("JWT_SECRET", "secret"),
		JWTExpiry:   expiry,
		S3Key:       getEnv("S3_KEY", ""),
		S3Secret:    getEnv("S3_SECRET", ""),
		S3Region:    getEnv("S3_REGION", "us-east-1"),
		S3Bucket:        getEnv("S3_BUCKET", ""),
		TraccarURL:      getEnv("TRACCAR_URL", "http://traccar:8082"),
		TraccarEmail:    getEnv("TRACCAR_EMAIL", "admin@fleetflow.cl"),
		TraccarPassword: getEnv("TRACCAR_PASSWORD", "admin123"),
	}
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
