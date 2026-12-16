package config

import (
	"crypto/rand"
	"encoding/hex"
	"os"
)

// Config holds runtime configuration loaded from environment variables.
type Config struct {
	Addr          string
	DBPath        string
	BaseURL       string
	AdminPassword string
	SessionSecret string
	SMTPHost      string
	SMTPPort      string
	SMTPUser      string
	SMTPPass      string
	SMTPFrom      string
}

// Load reads configuration from environment variables with safe local defaults.
func Load() Config {
	return Config{
		Addr:          getEnv("PORT", ":8080"),
		DBPath:        getEnv("DB_PATH", "billboard.db"),
		BaseURL:       getEnv("BASE_URL", "http://localhost:8080"),
		AdminPassword: getEnv("ADMIN_PASSWORD", "admin123"),
		SessionSecret: getEnv("SESSION_SECRET", randomHex(32)),
		SMTPHost:      os.Getenv("SMTP_HOST"),
		SMTPPort:      getEnv("SMTP_PORT", "587"),
		SMTPUser:      os.Getenv("SMTP_USER"),
		SMTPPass:      os.Getenv("SMTP_PASS"),
		SMTPFrom:      getEnv("SMTP_FROM", "noreply@thebillboard.local"),
	}
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func randomHex(n int) string {
	b := make([]byte, n)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}
