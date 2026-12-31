package config

// Config holds user-provided configuration values.
type Config struct {
	Name        string
	Description string
	Version     string
	AuthPath    string
	Handlers    Handlers
}
