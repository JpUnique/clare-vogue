package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/joho/godotenv"
)

type Config struct {
	// Database
	DatabaseURL               string
	DatabasePoolMax           int
	DatabaseConnectionTimeout int

	// Server
	Port        int
	NodeEnv     string
	CORSOrigins []string

	// JWT
	JWTAccessSecret  string
	JWTRefreshSecret string
}

func Load() (*Config, error) {
	godotenv.Load()

	cfg := &Config{
		DatabaseURL:               os.Getenv("DATABASE_URL"),
		DatabasePoolMax:           getEnvInt("DATABASE_POOL_MAX", 20),
		DatabaseConnectionTimeout: getEnvInt("DATABASE_CONNECTION_TIMEOUT_MS", 10000),
		Port:                      getEnvInt("PORT", 5001),
		NodeEnv:                   os.Getenv("NODE_ENV"),
		JWTAccessSecret:           os.Getenv("JWT_ACCESS_SECRET"),
		JWTRefreshSecret:          os.Getenv("JWT_REFRESH_SECRET"),
	}

	corsOrigins := os.Getenv("CORS_ORIGINS")
	if corsOrigins != "" {
		cfg.CORSOrigins = strings.Split(corsOrigins, ",")
		for i := range cfg.CORSOrigins {
			cfg.CORSOrigins[i] = strings.TrimSpace(cfg.CORSOrigins[i])
		}
	}

	if err := cfg.Validate(); err != nil {
		return nil, err
	}

	return cfg, nil
}

func (c *Config) Validate() error {
	if c.DatabaseURL == "" {
		return fmt.Errorf("DATABASE_URL is required")
	}
	if c.JWTAccessSecret == "" {
		return fmt.Errorf("JWT_ACCESS_SECRET is required")
	}
	if c.JWTRefreshSecret == "" {
		return fmt.Errorf("JWT_REFRESH_SECRET is required")
	}
	return nil
}

func (c *Config) IsProduction() bool {
	return c.NodeEnv == "production"
}

func getEnvInt(key string, defaultVal int) int {
	valStr := os.Getenv(key)
	if val, err := strconv.Atoi(valStr); err == nil {
		return val
	}
	return defaultVal
}
