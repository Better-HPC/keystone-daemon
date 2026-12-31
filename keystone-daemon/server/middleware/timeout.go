package middleware

import (
	"net/http"
	"time"
)

// Timeout is an HTTP middleware that enforces a time limit on requests.
//
// A 503 Service Unavailable error is returned when the time limit is exceeded.
func Timeout(limit time.Duration) Middleware {
	return func(next http.Handler) http.Handler {
		return http.TimeoutHandler(next, limit, "Server timeout\n")
	}
}
