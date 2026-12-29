package middleware

import (
	"net/http"
	"time"
)

func Timeout(limit time.Duration) Middleware {
	return func(next http.Handler) http.Handler {
		return http.TimeoutHandler(next, limit, "Server timeout\n")
	}
}
