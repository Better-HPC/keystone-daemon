package main

import (
	"fmt"
	"log"
	"os"

	kdaemon "github.com/Better-HPC/keystone-daemon"
	kconfig "github.com/Better-HPC/keystone-daemon/config"
)

func main() {
	code, err := kdaemon.Run(kconfig.Config{
		Name:        "daemon-example",
		Version:     "0.0.0",
		Description: "This is a demo applciation for building Keystone Daemons.",
		AuthPath:    "./tmp.db",
		Handlers: kconfig.Handlers{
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

func getInventory(kconfig.GetInventoryRequest) (kconfig.GetInventoryResponse, error) {
	log.Println("get inventory")
	return kconfig.GetInventoryResponse{}, nil
}

func createProvision(kconfig.CreateProvisionRequest) (kconfig.CreateProvisionResponse, error) {
	log.Println("create provision")
	return kconfig.CreateProvisionResponse{}, nil
}

func listProvisions(kconfig.ListProvisionsRequest) (kconfig.ListProvisionsResponse, error) {
	log.Println("list provisions")
	return kconfig.ListProvisionsResponse{}, nil
}

func getProvision(id string, _ kconfig.GetProvisionRequest) (kconfig.GetProvisionResponse, error) {
	log.Printf("get provision %q", id)
	return kconfig.GetProvisionResponse{}, nil
}

func updateProvision(id string, _ kconfig.UpdateProvisionRequest) (kconfig.UpdateProvisionResponse, error) {
	log.Printf("update provision %q", id)
	return kconfig.UpdateProvisionResponse{}, nil
}

func deleteProvision(id string, _ kconfig.DeleteProvisionRequest) (kconfig.DeleteProvisionResponse, error) {
	log.Printf("delete provision %q", id)
	return kconfig.DeleteProvisionResponse{}, nil
}
