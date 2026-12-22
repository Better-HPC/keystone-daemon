// Command minimal is the smallest application built on keystone.
package main

import (
	"os"

	keystone "github.com/Better-HPC/keystone-daemon"
)

func main() {
	os.Exit(keystone.Run(keystone.Config{
		Description:  "A description for myapp.",
		Name:         "myapp",
		Version:      "0.0.0",
		DatabasePath: "./tmp.db",
	}))
}
