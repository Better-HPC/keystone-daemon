// Command minimal is the smallest application built on keystone.
package main

import (
	"fmt"
	"log"
	"os"

	keystone "github.com/Better-HPC/keystone-daemon"
	"github.com/Better-HPC/keystone-daemon/config"
	"github.com/Better-HPC/keystone-daemon/server"
)

func main() {
	code, err := keystone.Run(config.Config{
		Description:  "A description for myapp.",
		Name:         "myapp",
		Version:      "0.0.0",
		DatabasePath: "./tmp.db",
		Handlers: server.Handlers{
			GetVersion:      getVersion,
			GetInventory:    getInventory,
			CreateProvision: createProvision,
			ListProvisions:  listProvisions,
			GetProvision:    getProvision,
			UpdateProvision: updateProvision,
			DeleteProvision: deleteProvision,
		},
	})

	if err != nil {
		fmt.Fprintln(os.Stderr, err)
	}

	os.Exit(code)
}

// The functions below are placeholders. Replace their bodies with real logic.

func getVersion(server.GetVersionRequest) (server.GetVersionResponse, error) {
	log.Println("get version")
	return server.GetVersionResponse{}, nil
}

func getInventory(server.GetInventoryRequest) (server.GetInventoryResponse, error) {
	log.Println("get inventory")
	return server.GetInventoryResponse{}, nil
}

func createProvision(server.CreateProvisionRequest) (server.CreateProvisionResponse, error) {
	log.Println("create provision")
	return server.CreateProvisionResponse{}, nil
}

func listProvisions(server.ListProvisionsRequest) (server.ListProvisionsResponse, error) {
	log.Println("list provisions")
	return server.ListProvisionsResponse{}, nil
}

func getProvision(id string, _ server.GetProvisionRequest) (server.GetProvisionResponse, error) {
	log.Printf("get provision %q", id)
	return server.GetProvisionResponse{}, nil
}

func updateProvision(id string, _ server.UpdateProvisionRequest) (server.UpdateProvisionResponse, error) {
	log.Printf("update provision %q", id)
	return server.UpdateProvisionResponse{}, nil
}

func deleteProvision(id string, _ server.DeleteProvisionRequest) (server.DeleteProvisionResponse, error) {
	log.Printf("delete provision %q", id)
	return server.DeleteProvisionResponse{}, nil
}
