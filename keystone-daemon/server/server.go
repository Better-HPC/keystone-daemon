package server

import (
	"crypto/tls"
	"net/http"
	"time"
)

func Serve(address string, timeout time.Duration, tlsCert, tlsKey string) error {

	// Define API routes
	mux := http.NewServeMux()
	mux.HandleFunc("GET /version/{$}", getVersion)
	mux.HandleFunc("GET /inventory/{$}", getInventory)
	mux.HandleFunc("POST /provision/{$}", createProvisions)
	mux.HandleFunc("GET /provision/{$}", listProvisions)
	mux.HandleFunc("GET /provision/{id}", getProvision)
	mux.HandleFunc("PUT /provision/{id}", updateProvision)
	mux.HandleFunc("DELETE /provision/{id}", deleteProvision)

	// Wrap endpoints in middleware
	handler := http.TimeoutHandler(mux, timeout*time.Second, "Server timeout\n")

	server := &http.Server{
		Addr:      address,
		Handler:   handler,
		TLSConfig: &tls.Config{MinVersion: tls.VersionTLS12},
	}

	if tlsCert == "" || tlsKey == "" {
		return server.ListenAndServe()
	}

	return server.ListenAndServeTLS(tlsCert, tlsKey)
}
