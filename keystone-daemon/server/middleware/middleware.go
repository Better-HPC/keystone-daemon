package middleware

import "net/http"

// Middleware wraps an HTTP handler with additional behavior.
type Middleware func(next http.Handler) http.Handler
