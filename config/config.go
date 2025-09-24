package config

import (
	"log"
	"os"
	"time"
)

// AppConfig holds application configuration values loaded from environment variables
type AppConfig struct {
    AppName        string
    Env            string
    Port           string
    JWTSecret      string
    TokenTTL       time.Duration
    DatabasePath   string
    AutoMigrate    bool
    SeedDemoData   bool
}

// Load loads configuration from environment variables with sensible defaults.
func Load() AppConfig {
    cfg := AppConfig{
        AppName:      getEnv("APP_NAME", "Hospital Management API"),
        Env:          getEnv("APP_ENV", "development"),
        Port:         getEnv("APP_PORT", "8080"),
        JWTSecret:    getEnv("JWT_SECRET", "dev-secret-change-me"),
        DatabasePath: getEnv("SQLITE_PATH", "hospital.db"),
        AutoMigrate:  getEnv("AUTO_MIGRATE", "true") == "true",
        SeedDemoData: getEnv("SEED_DEMO_DATA", "true") == "true",
    }

    // Token TTL in minutes
    ttlMinutes := getEnv("TOKEN_TTL_MIN", "120")
    if d, err := time.ParseDuration(ttlMinutes + "m"); err == nil {
        cfg.TokenTTL = d
    } else {
        log.Printf("invalid TOKEN_TTL_MIN, defaulting to 120m: %v", err)
        cfg.TokenTTL = 120 * time.Minute
    }
    return cfg
}

func getEnv(key, def string) string {
    if v := os.Getenv(key); v != "" {
        return v
    }
    return def
}


