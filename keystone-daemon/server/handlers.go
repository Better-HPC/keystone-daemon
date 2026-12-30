package server

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"

	"github.com/Better-HPC/keystone-daemon/config"
	"github.com/go-playground/validator/v10"
)

const maxBodyBytes = 1 << 20 // 1 MiB

func getRoot(name string, version string) http.HandlerFunc {
	body := name + " " + version + "\n"

	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		_, _ = io.WriteString(w, body)
	}
}

func getVersion(version string) http.HandlerFunc {
	resp := config.GetVersionResponse{Version: version}

	return func(w http.ResponseWriter, r *http.Request) {
		respond(w, http.StatusOK, resp, nil)
	}
}

func getInventory(fn config.GetInventoryFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		resp, err := fn(config.GetInventoryRequest{})
		respond(w, http.StatusOK, resp, err)
	}
}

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

func listProvisions(fn config.ListProvisionsFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		resp, err := fn(config.ListProvisionsRequest{})
		respond(w, http.StatusOK, resp, err)
	}
}

func getProvision(fn config.GetProvisionFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		resp, err := fn(r.PathValue("id"), config.GetProvisionRequest{})
		respond(w, http.StatusOK, resp, err)
	}
}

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

func deleteProvision(fn config.DeleteProvisionFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		resp, err := fn(r.PathValue("id"), config.DeleteProvisionRequest{})
		respond(w, http.StatusNonAuthoritativeInfo, resp, err)
	}
}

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
