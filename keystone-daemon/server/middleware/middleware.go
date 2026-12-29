// Package middleware provides HTTP middleware for the API server.
//
// Each middleware is a constructor that takes its settings and returns a Middleware.
package middleware

import "net/http"

// Middleware wraps a handler with additional behavior.
type Middleware func(next http.Handler) http.Handler
