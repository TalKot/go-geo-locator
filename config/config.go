package config

import (
	"encoding/json"
	"fmt"
	"os"
	"time"
)

// Config holds all service configuration.
type Config struct {
	Env               string        `json:"-"` // active environment: "dev" or "prod"
	Port              string        `json:"port"`
	DBType            string        `json:"db_type"`
	DBPath            string        `json:"db_path"`
	RateLimitRequests int           `json:"rate_limit_requests"`
	RateLimitWindow   time.Duration `json:"-"` // derived from RateLimitWindowSeconds after load
	// RateLimitWindowSeconds is the raw JSON value; use RateLimitWindow at runtime.
	RateLimitWindowSeconds int `json:"rate_limit_window_seconds"`
}

// Load selects and returns the configuration for the current environment.
//
// The active environment is controlled by the ENV environment variable:
//   - "prod"         → config/prod.json
//   - anything else  → config/dev.json  (default for local development)
//
// Any field can be overridden at runtime by setting the corresponding
// environment variable (see overrideFromEnv).
func Load() (Config, error) {
	env := os.Getenv("ENV")

	var path, activeEnv string
	switch env {
	case "prod":
		path = "config/prod.json"
		activeEnv = "prod"
	default:
		// Development / localhost fallback.
		path = "config/dev.json"
		activeEnv = "dev"
	}

	cfg, err := loadFromFile(path)
	if err != nil {
		return Config{}, fmt.Errorf("load config (%s): %w", path, err)
	}

	cfg.Env = activeEnv

	overrideFromEnv(&cfg)

	cfg.RateLimitWindow = time.Duration(cfg.RateLimitWindowSeconds) * time.Second

	if err := cfg.validate(); err != nil {
		return Config{}, fmt.Errorf("invalid config (%s): %w", path, err)
	}

	return cfg, nil
}

// validate checks that all required config fields hold usable values.
func (c Config) validate() error {
	if c.Port == "" {
		return fmt.Errorf("port must not be empty")
	}
	if c.DBType == "" {
		return fmt.Errorf("db_type must not be empty")
	}
	if c.DBPath == "" {
		return fmt.Errorf("db_path must not be empty")
	}
	if c.RateLimitRequests <= 0 {
		return fmt.Errorf("rate_limit_requests must be greater than 0, got %d", c.RateLimitRequests)
	}
	if c.RateLimitWindowSeconds <= 0 {
		return fmt.Errorf("rate_limit_window_seconds must be greater than 0, got %d", c.RateLimitWindowSeconds)
	}
	return nil
}

// loadFromFile reads and parses a JSON config file.
func loadFromFile(path string) (Config, error) {
	f, err := os.Open(path)
	if err != nil {
		return Config{}, fmt.Errorf("open: %w", err)
	}
	defer f.Close()

	var cfg Config
	if err := json.NewDecoder(f).Decode(&cfg); err != nil {
		return Config{}, fmt.Errorf("decode: %w", err)
	}
	return cfg, nil
}

// overrideFromEnv allows any config value to be overridden at runtime via
// environment variables, so secrets and deployment-specific values never
// have to live in the JSON files.
func overrideFromEnv(cfg *Config) {
	if v := os.Getenv("PORT"); v != "" {
		cfg.Port = v
	}
	if v := os.Getenv("IP_DB_TYPE"); v != "" {
		cfg.DBType = v
	}
	if v := os.Getenv("IP_DB_PATH"); v != "" {
		cfg.DBPath = v
	}
	if v := os.Getenv("RATE_LIMIT_REQUESTS"); v != "" {
		if n, err := parseInt(v); err == nil {
			cfg.RateLimitRequests = n
		}
	}
	if v := os.Getenv("RATE_LIMIT_WINDOW_SECONDS"); v != "" {
		if n, err := parseInt(v); err == nil {
			cfg.RateLimitWindowSeconds = n
		}
	}
}

func parseInt(s string) (int, error) {
	var n int
	_, err := fmt.Sscan(s, &n)
	return n, err
}
