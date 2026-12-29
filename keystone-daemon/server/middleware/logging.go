package middleware

import (
	"fmt"
	"net/http"
	"os"
	"time"
)

type statusWriter struct {
	http.ResponseWriter
	status int
}

func (w *statusWriter) WriteHeader(status int) {
	w.status = status
	w.ResponseWriter.WriteHeader(status)
}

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
