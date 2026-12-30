package config

// Config holds caller-provided application values.
type Config struct {
	Name         string
	Description  string
	Version      string
	DatabasePath string
	Handlers     Handlers
}
