package server

import (
	"crypto/tls"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"time"

	"github.com/Better-HPC/keystone-daemon/auth"
	"github.com/Better-HPC/keystone-daemon/config"
	"github.com/Better-HPC/keystone-daemon/server/middleware"
)

// NewServer creates a new HTTP server configured according to the provided settings.
//
// The server is configured using the following arguments:
//   - address: The network address to bind to.
//   - handlers: The functions that implement the API operations.
//   - name: The application name, reported by the root endpoint.
//   - version: The application version, reported by the version endpoint.
//   - timeout: The time limit for handling a request.
//   - rateLimit: The maximum requests per client host per second (0 disables).
//   - keys: The validator used to check API keys.
//
// An error is returned if any handler or the key validator is missing.
func NewServer(
	address string,
	handlers config.Handlers,
	name string,
	version string,
	timeout time.Duration,
	rateLimit int,
	keys *auth.KeyStore,
) (*http.Server, error) {

	// Require all HTTP handlers to be provided
	if handlers.GetInventory == nil ||
		handlers.CreateProvision == nil ||
		handlers.ListProvisions == nil ||
		handlers.GetProvision == nil ||
		handlers.UpdateProvision == nil ||
		handlers.DeleteProvision == nil {
		return nil, errors.New("server: all handler functions are required")
	}

	// Define API routes
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", getRoot(name, version))
	mux.HandleFunc("GET /version/{$}", getVersion(version))

	// Versioned routes require an API key
	requireKey := middleware.Authentication(keys)
	mux.Handle("GET /v1/inventory/{$}", requireKey(getInventory(handlers.GetInventory)))
	mux.Handle("POST /v1/provision/{$}", requireKey(createProvisions(handlers.CreateProvision)))
	mux.Handle("GET /v1/provision/{$}", requireKey(listProvisions(handlers.ListProvisions)))
	mux.Handle("GET /v1/provision/{id}", requireKey(getProvision(handlers.GetProvision)))
	mux.Handle("PUT /v1/provision/{id}", requireKey(updateProvision(handlers.UpdateProvision)))
	mux.Handle("DELETE /v1/provision/{id}", requireKey(deleteProvision(handlers.DeleteProvision)))

	// Add middleware (added in reverse order of execution)
	var handler http.Handler = mux
	handler = middleware.Timeout(timeout)(handler)
	handler = middleware.Limiting(rateLimit)(handler)
	handler = middleware.Logging()(handler)

	return &http.Server{
		Addr:      address,
		Handler:   handler,
		ErrorLog:  slog.NewLogLogger(slog.NewTextHandler(os.Stderr, nil), slog.LevelError),
		TLSConfig: &tls.Config{MinVersion: tls.VersionTLS13},
	}, nil
}
