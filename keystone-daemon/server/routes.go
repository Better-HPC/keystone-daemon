package server

import "net/http"

func BuildHandlers() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /version/{$}", getVersion)
	mux.HandleFunc("GET /inventory/{$}", getInventory)
	mux.HandleFunc("POST /provision/{$}", createProvisions)
	mux.HandleFunc("GET /provision/{$}", listProvisions)
	mux.HandleFunc("GET /provision/{id}", getProvision)
	mux.HandleFunc("PUT /provision/{id}", updateProvision)
	mux.HandleFunc("DELETE /provision/{id}", deleteProvision)
	return mux
}
