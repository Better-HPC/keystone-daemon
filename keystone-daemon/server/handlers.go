package server

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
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
	resp := GetVersionResponse{Version: version}

	return func(w http.ResponseWriter, r *http.Request) {
		respond(w, http.StatusOK, resp, nil)
	}
}

func getInventory(fn GetInventoryFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		resp, err := fn(GetInventoryRequest{})
		respond(w, http.StatusOK, resp, err)
	}
}

func createProvisions(fn CreateProvisionFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req CreateProvisionRequest
		if !decode(w, r, &req) {
			return
		}

		resp, err := fn(req)
		respond(w, http.StatusCreated, resp, err)
	}
}

func listProvisions(fn ListProvisionsFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		resp, err := fn(ListProvisionsRequest{})
		respond(w, http.StatusOK, resp, err)
	}
}

func getProvision(fn GetProvisionFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		resp, err := fn(r.PathValue("id"), GetProvisionRequest{})
		respond(w, http.StatusOK, resp, err)
	}
}

func updateProvision(fn UpdateProvisionFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req UpdateProvisionRequest
		if !decode(w, r, &req) {
			return
		}

		resp, err := fn(r.PathValue("id"), req)
		respond(w, http.StatusCreated, resp, err)
	}
}

func deleteProvision(fn DeleteProvisionFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		resp, err := fn(r.PathValue("id"), DeleteProvisionRequest{})
		respond(w, http.StatusNonAuthoritativeInfo, resp, err)
	}
}

func decode(w http.ResponseWriter, r *http.Request, v any) bool {
	err := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxBodyBytes)).Decode(v)
	if err == nil || errors.Is(err, io.EOF) {
		return true
	}

	http.Error(w, "invalid request body", http.StatusBadRequest)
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
