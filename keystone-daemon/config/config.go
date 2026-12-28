package config

import "github.com/Better-HPC/keystone-daemon/server"

// Config holds caller-provided application values.
type Config struct {
	Name         string
	Description  string
	Version      string
	DatabasePath string
	Handlers     server.Handlers
}
