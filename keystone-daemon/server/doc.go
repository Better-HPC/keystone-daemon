// Package server is responsible for exposing the application as an HTTP API.
//
// The [NewServer] function returns an HTTP server configured to reflect user
// provided settings and handlers. All requests are logged, rate limited, and
// time limited according to the configuration values provided during server
// creation.
package server
