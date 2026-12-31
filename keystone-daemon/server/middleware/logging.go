package middleware

import (
	"fmt"
	"net/http"
	"os"
	"time"
)

// statusWriter wraps HTTP response writers and stores the response status code.
type statusWriter struct {
	http.ResponseWriter
	status int
}

// WriteHeader records the status code and writes the response header.
func (w *statusWriter) WriteHeader(status int) {
	w.status = status
	w.ResponseWriter.WriteHeader(status)
}

// Logging is an HTTP middleware that logs incoming request details to STDOUT.
//
// Displayed logs include the HTTP method, path, status code, client address,
// user agent, and duration for each request.
func Logging() Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			start := time.Now()

			sw := &statusWriter{
				ResponseWriter: w,
				status:         http.StatusOK,
			}

			next.ServeHTTP(sw, r)

			fmt.Fprintf(os.Stdout,
				"%-7s %q %d %q %q %s\n",
				r.Method,
				r.URL.Path,
				sw.status,
				r.RemoteAddr,
				r.UserAgent(),
				time.Since(start),
			)
		})
	}
}
