package database

import (
	"errors"
	"os"
	"testing"

	"geo-locator/logger"
)

func writeTempCSV(t *testing.T, content string) string {
	t.Helper()
	f, err := os.CreateTemp(t.TempDir(), "ips-*.csv")
	if err != nil {
		t.Fatalf("create temp file: %v", err)
	}
	if _, err := f.WriteString(content); err != nil {
		t.Fatalf("write temp file: %v", err)
	}
	f.Close()
	return f.Name()
}

func TestCSVDatabase_Lookup(t *testing.T) {
	csv := `
# ip,city,country
2.22.233.0/24,London,GB
8.8.8.8,Mountain View,US
`
	path := writeTempCSV(t, csv)
	db, err := NewCSVDatabase(path, logger.NewDiscard())
	if err != nil {
		t.Fatalf("NewCSVDatabase: %v", err)
	}

	tests := []struct {
		name        string
		ip          string
		wantCountry string
		wantCity    string
		wantErr     error
	}{
		{
			name:        "matches CIDR range",
			ip:          "2.22.233.100",
			wantCountry: "GB",
			wantCity:    "London",
		},
		{
			name:        "matches CIDR lower bound",
			ip:          "2.22.233.0",
			wantCountry: "GB",
			wantCity:    "London",
		},
		{
			name:        "matches CIDR upper bound",
			ip:          "2.22.233.255",
			wantCountry: "GB",
			wantCity:    "London",
		},
		{
			name:        "matches exact IP",
			ip:          "8.8.8.8",
			wantCountry: "US",
			wantCity:    "Mountain View",
		},
		{
			name:    "ip not in database",
			ip:      "1.2.3.4",
			wantErr: ErrNotFound,
		},
		{
			name:    "invalid ip string",
			ip:      "not-an-ip",
			wantErr: errors.New("invalid ip address: not-an-ip"),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			loc, err := db.Lookup(tt.ip)

			if tt.wantErr != nil {
				if err == nil {
					t.Fatalf("expected error, got nil")
				}
				if tt.wantErr == ErrNotFound && !errors.Is(err, ErrNotFound) {
					t.Fatalf("expected ErrNotFound, got %v", err)
				}
				return
			}

			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if loc.Country != tt.wantCountry {
				t.Errorf("country: got %q, want %q", loc.Country, tt.wantCountry)
			}
			if loc.City != tt.wantCity {
				t.Errorf("city: got %q, want %q", loc.City, tt.wantCity)
			}
		})
	}
}

func TestNewCSVDatabase_InvalidFile(t *testing.T) {
	_, err := NewCSVDatabase("/nonexistent/path/ips.csv", logger.NewDiscard())
	if err == nil {
		t.Fatal("expected error for missing file, got nil")
	}
}

func TestNewCSVDatabase_MalformedRow(t *testing.T) {
	path := writeTempCSV(t, "only-one-field\n")
	_, err := NewCSVDatabase(path, logger.NewDiscard())
	if err == nil {
		t.Fatal("expected error for malformed row, got nil")
	}
}

func TestNewCSVDatabase_InvalidIPField(t *testing.T) {
	path := writeTempCSV(t, "not-an-ip,City,Country\n")
	_, err := NewCSVDatabase(path, logger.NewDiscard())
	if err == nil {
		t.Fatal("expected error for invalid IP field, got nil")
	}
}
