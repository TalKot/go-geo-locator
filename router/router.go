package router

import (
	"net/http"

	"geo-locator/handler"
)

// New registers all API routes and returns the configured HTTP handler.
func New(h *handler.Handler) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /v1/find-country", h.FindCountry)
	return mux
}
