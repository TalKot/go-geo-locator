package database

import (
	"errors"
	"fmt"

	"geo-locator/config"
	"geo-locator/logger"
)

// ErrNotFound is returned when an IP address has no matching entry in the database.
var ErrNotFound = errors.New("ip not found")

// Location holds the geographical result of an IP lookup.
type Location struct {
	Country string
	City    string
}

// IPDatabase is the interface that all IP lookup backends must implement.
// To add a new backend, implement this interface and register it in New.
type IPDatabase interface {
	Lookup(ip string) (Location, error)
}

// New constructs the IPDatabase implementation selected by cfg.DBType.
func New(cfg config.Config, log *logger.Logger) (IPDatabase, error) {
	log.Info("initializing database", "type", cfg.DBType, "path", cfg.DBPath)

	switch cfg.DBType {
	case "csv":
		return NewCSVDatabase(cfg.DBPath, log)
	default:
		return nil, fmt.Errorf("unsupported database type %q; supported types: csv", cfg.DBType)
	}
}
