package config

import (
	"os"
	"testing"
	"time"
)

func TestLoad_DevIsDefault(t *testing.T) {
	os.Unsetenv("ENV")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}

	if cfg.Port == "" {
		t.Error("expected non-empty port")
	}
	if cfg.DBType == "" {
		t.Error("expected non-empty db_type")
	}
	if cfg.RateLimitWindow == 0 {
		t.Error("expected non-zero rate limit window")
	}
}

// TestLoad_ProdEnv verifies that prod.json is selected when ENV=prod.
// Since prod.json contains placeholder values, Load() is expected to fail
// validation — confirming that the file was read and validated.
func TestLoad_ProdEnv(t *testing.T) {
	t.Setenv("ENV", "prod")

	_, err := Load()
	if err == nil {
		t.Fatal("expected validation error for prod.json placeholder values, got nil")
	}
}

func TestLoad_EnvVarOverridesJSONValue(t *testing.T) {
	os.Unsetenv("ENV")
	t.Setenv("PORT", "9090")
	t.Setenv("RATE_LIMIT_REQUESTS", "42")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}

	if cfg.Port != "9090" {
		t.Errorf("port: got %q, want %q", cfg.Port, "9090")
	}
	if cfg.RateLimitRequests != 42 {
		t.Errorf("rate_limit_requests: got %d, want 42", cfg.RateLimitRequests)
	}
}

func TestLoad_RateLimitWindowDerived(t *testing.T) {
	os.Unsetenv("ENV")
	t.Setenv("RATE_LIMIT_WINDOW_SECONDS", "120")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}

	if cfg.RateLimitWindow != 120*time.Second {
		t.Errorf("rate limit window: got %v, want 120s", cfg.RateLimitWindow)
	}
}

func TestLoad_MissingFileReturnsError(t *testing.T) {
	_, err := loadFromFile("/nonexistent/config.json")
	if err == nil {
		t.Fatal("expected error for missing file, got nil")
	}
}

func TestValidate_ZeroRateLimitRequests(t *testing.T) {
	cfg := Config{
		Port:                   "8080",
		DBType:                 "csv",
		DBPath:                 "data/ips.csv",
		RateLimitRequests:      0,
		RateLimitWindowSeconds: 60,
	}
	if err := cfg.validate(); err == nil {
		t.Fatal("expected error for rate_limit_requests=0, got nil")
	}
}

func TestValidate_ZeroRateLimitWindow(t *testing.T) {
	cfg := Config{
		Port:                   "8080",
		DBType:                 "csv",
		DBPath:                 "data/ips.csv",
		RateLimitRequests:      10,
		RateLimitWindowSeconds: 0,
	}
	if err := cfg.validate(); err == nil {
		t.Fatal("expected error for rate_limit_window_seconds=0, got nil")
	}
}

func TestValidate_EmptyRequiredFields(t *testing.T) {
	tests := []struct {
		name string
		cfg  Config
	}{
		{
			name: "empty port",
			cfg:  Config{DBType: "csv", DBPath: "data/ips.csv", RateLimitRequests: 10, RateLimitWindowSeconds: 60},
		},
		{
			name: "empty db_type",
			cfg:  Config{Port: "8080", DBPath: "data/ips.csv", RateLimitRequests: 10, RateLimitWindowSeconds: 60},
		},
		{
			name: "empty db_path",
			cfg:  Config{Port: "8080", DBType: "csv", RateLimitRequests: 10, RateLimitWindowSeconds: 60},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := tt.cfg.validate(); err == nil {
				t.Fatalf("expected validation error, got nil")
			}
		})
	}
}
