package handler

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"geo-locator/database"
	"geo-locator/logger"
	"geo-locator/ratelimit"
)

// mockDB is a test double for database.IPDatabase.
type mockDB struct {
	result database.Location
	err    error
}

func (m *mockDB) Lookup(_ string) (database.Location, error) {
	return m.result, m.err
}

func newHandler(db database.IPDatabase, limit int) *Handler {
	limiter := ratelimit.New(limit, time.Minute)
	return New(db, limiter, logger.NewDiscard())
}

func get(h *Handler, url string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodGet, url, nil)
	req.RemoteAddr = "1.2.3.4:5000"
	w := httptest.NewRecorder()
	h.FindCountry(w, req)
	return w
}

func decodeBody(t *testing.T, w *httptest.ResponseRecorder) map[string]string {
	t.Helper()
	var body map[string]string
	if err := json.NewDecoder(w.Body).Decode(&body); err != nil {
		t.Fatalf("decode response body: %v", err)
	}
	return body
}

func TestFindCountry_Success(t *testing.T) {
	db := &mockDB{result: database.Location{Country: "GB", City: "London"}}
	h := newHandler(db, 100)

	w := get(h, "/v1/find-country?ip=2.22.233.255")

	if w.Code != http.StatusOK {
		t.Fatalf("status: got %d, want %d", w.Code, http.StatusOK)
	}
	body := decodeBody(t, w)
	if body["country"] != "GB" {
		t.Errorf("country: got %q, want %q", body["country"], "GB")
	}
	if body["city"] != "London" {
		t.Errorf("city: got %q, want %q", body["city"], "London")
	}
}

func TestFindCountry_MissingIPParam(t *testing.T) {
	h := newHandler(&mockDB{}, 100)

	w := get(h, "/v1/find-country")

	if w.Code != http.StatusBadRequest {
		t.Fatalf("status: got %d, want %d", w.Code, http.StatusBadRequest)
	}
	body := decodeBody(t, w)
	if body["error"] == "" {
		t.Error("expected non-empty error field")
	}
}

func TestFindCountry_InvalidIP(t *testing.T) {
	h := newHandler(&mockDB{}, 100)

	w := get(h, "/v1/find-country?ip=not-an-ip")

	if w.Code != http.StatusBadRequest {
		t.Fatalf("status: got %d, want %d", w.Code, http.StatusBadRequest)
	}
}

func TestFindCountry_NotFound(t *testing.T) {
	db := &mockDB{err: database.ErrNotFound}
	h := newHandler(db, 100)

	w := get(h, "/v1/find-country?ip=1.2.3.4")

	if w.Code != http.StatusNotFound {
		t.Fatalf("status: got %d, want %d", w.Code, http.StatusNotFound)
	}
}

func TestFindCountry_DatabaseError(t *testing.T) {
	db := &mockDB{err: errors.New("connection refused")}
	h := newHandler(db, 100)

	w := get(h, "/v1/find-country?ip=1.2.3.4")

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("status: got %d, want %d", w.Code, http.StatusInternalServerError)
	}
}

func TestFindCountry_RateLimited(t *testing.T) {
	db := &mockDB{result: database.Location{Country: "US", City: "NY"}}
	h := newHandler(db, 2)

	// Exhaust the limit.
	get(h, "/v1/find-country?ip=8.8.8.8")
	get(h, "/v1/find-country?ip=8.8.8.8")

	w := get(h, "/v1/find-country?ip=8.8.8.8")

	if w.Code != http.StatusTooManyRequests {
		t.Fatalf("status: got %d, want %d", w.Code, http.StatusTooManyRequests)
	}
}

func TestFindCountry_ContentType(t *testing.T) {
	db := &mockDB{result: database.Location{Country: "US", City: "NY"}}
	h := newHandler(db, 100)

	w := get(h, "/v1/find-country?ip=8.8.8.8")

	ct := w.Header().Get("Content-Type")
	if ct != "application/json" {
		t.Errorf("Content-Type: got %q, want %q", ct, "application/json")
	}
}
