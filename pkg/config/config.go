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
	DatabaseURL   string
	CronSecret    string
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
	dbURL := getEnv("DATABASE_URL", os.Getenv("POSTGRES_URL"))
	return Config{
		Addr:          getEnv("PORT", ":8080"),
		DBPath:        getEnv("DB_PATH", "billboard.db"),
		DatabaseURL:   dbURL,
		CronSecret:    os.Getenv("CRON_SECRET"),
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

// DSNOrPath returns DatabaseURL when configured (Supabase/Postgres), otherwise DBPath (SQLite).
func (c Config) DSNOrPath() string {
	if c.DatabaseURL != "" {
		return c.DatabaseURL
	}
	return c.DBPath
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
