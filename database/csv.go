package database

import (
	"encoding/csv"
	"fmt"
	"net"
	"os"

	"geo-locator/logger"
)

// csvEntry represents a single row in the CSV database.
// It supports both exact IP matches and CIDR range matches.
type csvEntry struct {
	network *net.IPNet // set when the row specifies a CIDR range
	ip      net.IP     // set when the row specifies an exact IP
	city    string
	country string
}

// CSVDatabase is an IPDatabase backed by a comma-separated file.
// File format per row: ip_or_cidr,city,country
// Lines beginning with '#' are treated as comments and ignored.
type CSVDatabase struct {
	entries []csvEntry
}

// NewCSVDatabase loads and parses a CSV file from path.
func NewCSVDatabase(path string, log *logger.Logger) (*CSVDatabase, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("open csv file: %w", err)
	}
	defer f.Close()

	r := csv.NewReader(f)
	r.Comment = '#'
	r.TrimLeadingSpace = true

	records, err := r.ReadAll()
	if err != nil {
		return nil, fmt.Errorf("parse csv file: %w", err)
	}

	entries := make([]csvEntry, 0, len(records))
	for i, record := range records {
		if len(record) != 3 {
			return nil, fmt.Errorf("line %d: expected 3 fields (ip,city,country), got %d", i+1, len(record))
		}

		entry, err := parseEntry(record[0], record[1], record[2])
		if err != nil {
			return nil, fmt.Errorf("line %d: %w", i+1, err)
		}
		entries = append(entries, entry)
	}

	log.Info("csv database loaded", "path", path, "entries", len(entries))

	return &CSVDatabase{entries: entries}, nil
}

// Lookup returns the Location for ip, checking CIDR ranges and exact matches in order.
func (db *CSVDatabase) Lookup(ip string) (Location, error) {
	parsed := net.ParseIP(ip)
	if parsed == nil {
		return Location{}, fmt.Errorf("invalid ip address: %s", ip)
	}

	for _, e := range db.entries {
		if e.network != nil && e.network.Contains(parsed) {
			return Location{Country: e.country, City: e.city}, nil
		}
		if e.ip != nil && e.ip.Equal(parsed) {
			return Location{Country: e.country, City: e.city}, nil
		}
	}

	return Location{}, ErrNotFound
}

func parseEntry(ipOrCIDR, city, country string) (csvEntry, error) {
	entry := csvEntry{city: city, country: country}

	if _, network, err := net.ParseCIDR(ipOrCIDR); err == nil {
		entry.network = network
		return entry, nil
	}

	if ip := net.ParseIP(ipOrCIDR); ip != nil {
		entry.ip = ip
		return entry, nil
	}

	return csvEntry{}, fmt.Errorf("invalid IP address or CIDR: %q", ipOrCIDR)
}
