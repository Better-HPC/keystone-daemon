// Command minimal is the smallest application built on keystone.
package main

import (
	"fmt"
	"os"

	keystone "github.com/Better-HPC/keystone-daemon"
)

func main() {
	code, err := keystone.Run(keystone.Config{
		Description:  "A description for myapp.",
		Name:         "myapp",
		Version:      "0.0.0",
		DatabasePath: "./tmp.db",
	})

	if err != nil {
		fmt.Println(err)
	}

	os.Exit(code)
}
