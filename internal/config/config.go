package config

import (
	"os"
	"path/filepath"
	"time"
)

// Config holds runtime configuration sourced from environment variables.
type Config struct {
	Addr         string
	DataDir      string
	DBPath       string
	JWTSecret    string // optional override; empty means resolve/generate from DB
	BaseCurrency string
	TokenTTL     time.Duration
}

// Load reads configuration from the environment, applying sensible defaults.
func Load() *Config {
	dataDir := getenv("DATA_DIR", "./data")
	return &Config{
		Addr:         ":" + getenv("PORT", "8080"),
		DataDir:      dataDir,
		DBPath:       getenv("DB_PATH", filepath.Join(dataDir, "moneynote.db")),
		JWTSecret:    os.Getenv("JWT_SECRET"),
		BaseCurrency: getenv("BASE_CURRENCY", "CNY"),
		TokenTTL:     30 * 24 * time.Hour,
	}
}

func getenv(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}
