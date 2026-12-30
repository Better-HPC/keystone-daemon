package server

import (
	"crypto/tls"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"time"

	"github.com/Better-HPC/keystone-daemon/config"
	"github.com/Better-HPC/keystone-daemon/server/middleware"
)

func NewServer(address string, name string, version string, timeout time.Duration, rateLimit int, keys middleware.KeyValidator, h config.Handlers) (*http.Server, error) {
	if h.GetInventory == nil ||
		h.CreateProvision == nil ||
		h.ListProvisions == nil ||
		h.GetProvision == nil ||
		h.UpdateProvision == nil ||
		h.DeleteProvision == nil {
		return nil, errors.New("server: all handler functions are required")
	}

	if keys == nil {
		return nil, errors.New("server: a key validator is required")
	}

	// Define API routes
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", getRoot(name, version))
	mux.HandleFunc("GET /version/{$}", getVersion(version))

	// Versioned routes require an API key
	requireKey := middleware.Authentication(keys)
	mux.Handle("GET /v1/inventory/{$}", requireKey(getInventory(h.GetInventory)))
	mux.Handle("POST /v1/provision/{$}", requireKey(createProvisions(h.CreateProvision)))
	mux.Handle("GET /v1/provision/{$}", requireKey(listProvisions(h.ListProvisions)))
	mux.Handle("GET /v1/provision/{id}", requireKey(getProvision(h.GetProvision)))
	mux.Handle("PUT /v1/provision/{id}", requireKey(updateProvision(h.UpdateProvision)))
	mux.Handle("DELETE /v1/provision/{id}", requireKey(deleteProvision(h.DeleteProvision)))

	// Add middleware
	var handler http.Handler = mux
	handler = middleware.Timeout(timeout)(handler)
	handler = middleware.Limiting(rateLimit)(handler)
	handler = middleware.Logging()(handler)

	return &http.Server{
		Addr:      address,
		Handler:   handler,
		ErrorLog:  slog.NewLogLogger(slog.NewTextHandler(os.Stderr, nil), slog.LevelError),
		TLSConfig: &tls.Config{MinVersion: tls.VersionTLS12},
	}, nil
}
