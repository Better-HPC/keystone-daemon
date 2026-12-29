package server

import (
	"crypto/tls"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"time"

	"github.com/Better-HPC/keystone-daemon/server/middleware"
)

func NewServer(address string, name string, version string, timeout time.Duration, rateLimit int, h Handlers) (*http.Server, error) {
	if h.GetInventory == nil ||
		h.CreateProvision == nil ||
		h.ListProvisions == nil ||
		h.GetProvision == nil ||
		h.UpdateProvision == nil ||
		h.DeleteProvision == nil {
		return nil, errors.New("server: all handler functions are required")
	}

	// Define API routes
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", getRoot(name, version))
	mux.HandleFunc("GET /version/{$}", getVersion(version))
	mux.HandleFunc("GET /v1/inventory/{$}", getInventory(h.GetInventory))
	mux.HandleFunc("POST /v1/provision/{$}", createProvisions(h.CreateProvision))
	mux.HandleFunc("GET /v1/provision/{$}", listProvisions(h.ListProvisions))
	mux.HandleFunc("GET /v1/provision/{id}", getProvision(h.GetProvision))
	mux.HandleFunc("PUT /v1/provision/{id}", updateProvision(h.UpdateProvision))
	mux.HandleFunc("DELETE /v1/provision/{id}", deleteProvision(h.DeleteProvision))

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
