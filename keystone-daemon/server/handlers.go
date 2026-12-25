package server

import (
	"net/http"
)

func getVersion(w http.ResponseWriter, _ *http.Request) {
	w.WriteHeader(200)
}

func getInventory(w http.ResponseWriter, _ *http.Request) {
	w.WriteHeader(200)
}

func createProvisions(w http.ResponseWriter, _ *http.Request) {
	w.WriteHeader(201)
}

func listProvisions(w http.ResponseWriter, _ *http.Request) {
	w.WriteHeader(200)
}

func getProvision(w http.ResponseWriter, _ *http.Request) {
	w.WriteHeader(200)
}

func updateProvision(w http.ResponseWriter, _ *http.Request) {
	w.WriteHeader(201)
}

func deleteProvision(w http.ResponseWriter, _ *http.Request) {
	w.WriteHeader(203)
}
