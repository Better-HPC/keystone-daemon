// Command minimal is the smallest application built on keystone.
package main

import (
	"fmt"
	"log"
	"os"

	keystone "github.com/Better-HPC/keystone-daemon"
	"github.com/Better-HPC/keystone-daemon/config"
)

func main() {
	code, err := keystone.Run(config.Config{
		Description:  "A description for myapp.",
		Name:         "myapp",
		Version:      "0.0.0",
		DatabasePath: "./tmp.db",
		Handlers: config.Handlers{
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

func getInventory(config.GetInventoryRequest) (config.GetInventoryResponse, error) {
	log.Println("get inventory")
	return config.GetInventoryResponse{}, nil
}

func createProvision(config.CreateProvisionRequest) (config.CreateProvisionResponse, error) {
	log.Println("create provision")
	return config.CreateProvisionResponse{}, nil
}

func listProvisions(config.ListProvisionsRequest) (config.ListProvisionsResponse, error) {
	log.Println("list provisions")
	return config.ListProvisionsResponse{}, nil
}

func getProvision(id string, _ config.GetProvisionRequest) (config.GetProvisionResponse, error) {
	log.Printf("get provision %q", id)
	return config.GetProvisionResponse{}, nil
}

func updateProvision(id string, _ config.UpdateProvisionRequest) (config.UpdateProvisionResponse, error) {
	log.Printf("update provision %q", id)
	return config.UpdateProvisionResponse{}, nil
}

func deleteProvision(id string, _ config.DeleteProvisionRequest) (config.DeleteProvisionResponse, error) {
	log.Printf("delete provision %q", id)
	return config.DeleteProvisionResponse{}, nil
}
