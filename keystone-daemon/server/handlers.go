package server

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"

	"github.com/Better-HPC/keystone-daemon/config"
	"github.com/go-playground/validator/v10"
)

// maxBodyBytes defines the largest allowed request body.
const maxBodyBytes = 1 << 20 // 1 MiB

// getRoot returns a handler for the root endpoint.
//
// Responds with the application name and version as plain text.
func getRoot(name string, version string) http.HandlerFunc {
	body := name + " " + version + "\n"

	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		_, _ = io.WriteString(w, body)
	}
}

// getVersion returns a handler for the version endpoint.
//
// Responds with the application version as JSON.
func getVersion(version string) http.HandlerFunc {
	resp := config.GetVersionResponse{Version: version}

	return func(w http.ResponseWriter, r *http.Request) {
		respond(w, http.StatusOK, resp, nil)
	}
}

// getInventory returns a handler for retrieving the resource inventory.
func getInventory(fn config.GetInventoryFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		resp, err := fn(config.GetInventoryRequest{})
		respond(w, http.StatusOK, resp, err)
	}
}

// createProvisions returns a handler for creating provisions.
func createProvisions(fn config.CreateProvisionFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req config.CreateProvisionRequest
		if !decode(w, r, &req) {
			return
		}

		resp, err := fn(req)
		respond(w, http.StatusCreated, resp, err)
	}
}

// listProvisions returns a handler for listing provisions.
func listProvisions(fn config.ListProvisionsFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		resp, err := fn(config.ListProvisionsRequest{})
		respond(w, http.StatusOK, resp, err)
	}
}

// getProvision returns a handler for retrieving a single provision.
func getProvision(fn config.GetProvisionFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		resp, err := fn(r.PathValue("id"), config.GetProvisionRequest{})
		respond(w, http.StatusOK, resp, err)
	}
}

// updateProvision returns a handler for updating a provision.
func updateProvision(fn config.UpdateProvisionFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req config.UpdateProvisionRequest
		if !decode(w, r, &req) {
			return
		}

		resp, err := fn(r.PathValue("id"), req)
		respond(w, http.StatusCreated, resp, err)
	}
}

// deleteProvision returns a handler for deleting a provision.
func deleteProvision(fn config.DeleteProvisionFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		resp, err := fn(r.PathValue("id"), config.DeleteProvisionRequest{})
		respond(w, http.StatusNonAuthoritativeInfo, resp, err)
	}
}

// decode reads a JSON request body into v.
func decode(w http.ResponseWriter, r *http.Request, v any) bool {
	err := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxBodyBytes)).Decode(v)
	if err == nil || errors.Is(err, io.EOF) {
		return true
	}

	http.Error(w, "invalid request body", http.StatusBadRequest)

	var validate = validator.New(validator.WithRequiredStructEnabled())
	if err := validate.Struct(v); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return false
	}

	return false
}

// respond writes v as a JSON response with the given status code.
func respond(w http.ResponseWriter, status int, v any, err error) {
	var body []byte
	if err == nil {
		body, err = json.Marshal(v)
	}

	if err != nil {
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_, _ = w.Write(body)
}
