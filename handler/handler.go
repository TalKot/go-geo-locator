package handler

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net"
	"net/http"
	"strings"
	"time"

	"geo-locator/database"
	"geo-locator/logger"
	"geo-locator/ratelimit"
)

// Handler handles HTTP requests for the IP lookup service.
type Handler struct {
	db      database.IPDatabase
	limiter *ratelimit.RateLimiter
	logger  *logger.Logger
}

// New returns a Handler wired with the given database, rate limiter, and logger.
func New(db database.IPDatabase, limiter *ratelimit.RateLimiter, logger *logger.Logger) *Handler {
	return &Handler{db: db, limiter: limiter, logger: logger}
}

// FindCountry handles GET /v1/find-country?ip=<address>.
func (h *Handler) FindCountry(w http.ResponseWriter, r *http.Request) {
	start := time.Now()
	rec := &responseRecorder{ResponseWriter: w, statusCode: http.StatusOK}

	defer func() {
		h.logger.Info("request",
			"method", r.Method,
			"path", r.URL.Path,
			"client_ip", clientIP(r),
			"queried_ip", r.URL.Query().Get("ip"),
			"status", rec.statusCode,
			"duration_ms", time.Since(start).Milliseconds(),
		)
	}()

	ip := r.URL.Query().Get("ip")
	if ip == "" {
		writeError(rec, "missing required query parameter: ip", http.StatusBadRequest)
		return
	}

	if net.ParseIP(ip) == nil {
		writeError(rec, "invalid ip address", http.StatusBadRequest)
		return
	}

	cip := clientIP(r)
	if !h.limiter.Allow(cip) {
		h.logger.Warn("rate limit exceeded", "client_ip", cip)
		writeError(rec, "rate limit exceeded", http.StatusTooManyRequests)
		return
	}

	loc, err := h.db.Lookup(ip)
	if err != nil {
		if errors.Is(err, database.ErrNotFound) {
			writeError(rec, "no location found for the given ip", http.StatusNotFound)
			return
		}
		h.logger.Error("database lookup failed", "ip", ip, "error", err)
		writeError(rec, "internal server error", http.StatusInternalServerError)
		return
	}

	writeJSON(rec, http.StatusOK, map[string]string{
		"country": loc.Country,
		"city":    loc.City,
	})
}

// responseRecorder wraps http.ResponseWriter to capture the written status code.
type responseRecorder struct {
	http.ResponseWriter
	statusCode int
}

func (rr *responseRecorder) WriteHeader(code int) {
	rr.statusCode = code
	rr.ResponseWriter.WriteHeader(code)
}

// clientIP extracts the originating IP from the request.
// It respects the X-Forwarded-For header when the service runs behind a proxy.
func clientIP(r *http.Request) string {
	if forwarded := r.Header.Get("X-Forwarded-For"); forwarded != "" {
		return strings.TrimSpace(strings.SplitN(forwarded, ",", 2)[0])
	}
	ip, _, _ := net.SplitHostPort(r.RemoteAddr)
	return ip
}

func writeError(w http.ResponseWriter, msg string, code int) {
	writeJSON(w, code, map[string]string{"error": msg})
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	if err := json.NewEncoder(w).Encode(v); err != nil {
		slog.Error("failed to encode json response", "error", err)
	}
}
