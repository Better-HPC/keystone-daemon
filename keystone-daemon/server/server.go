package server

import (
	"crypto/tls"
	"errors"
	"net/http"
	"time"
)

func NewServer(address string, timeout time.Duration, h Handlers) (*http.Server, error) {
	if h.GetVersion == nil || h.GetInventory == nil || h.CreateProvision == nil ||
		h.ListProvisions == nil || h.GetProvision == nil || h.UpdateProvision == nil ||
		h.DeleteProvision == nil {
		return nil, errors.New("server: all handler functions are required")
	}

	// Define API routes
	mux := http.NewServeMux()
	mux.HandleFunc("GET /version/{$}", getVersion(h.GetVersion))
	mux.HandleFunc("GET /inventory/{$}", getInventory(h.GetInventory))
	mux.HandleFunc("POST /provision/{$}", createProvisions(h.CreateProvision))
	mux.HandleFunc("GET /provision/{$}", listProvisions(h.ListProvisions))
	mux.HandleFunc("GET /provision/{id}", getProvision(h.GetProvision))
	mux.HandleFunc("PUT /provision/{id}", updateProvision(h.UpdateProvision))
	mux.HandleFunc("DELETE /provision/{id}", deleteProvision(h.DeleteProvision))

	// Wrap endpoints in middleware
	handler := http.TimeoutHandler(mux, timeout, "Server timeout\n")

	return &http.Server{
		Addr:      address,
		Handler:   handler,
		TLSConfig: &tls.Config{MinVersion: tls.VersionTLS12},
	}, nil
}
