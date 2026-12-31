package middleware

import (
	"errors"
	"net/http"
	"strings"

	"github.com/Better-HPC/keystone-daemon/auth"
)

// Authentication is an HTTP middleware that enforces bearer token authentication.
//
// Keys are read from the Authorization header using the Bearer scheme. Requests
// with a missing or invalid key are rejected with a 401 Unauthorized error.
// Other validation errors result in a 500 Internal Server Error.
func Authentication(keys *auth.KeyStore) Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			scheme, key, _ := strings.Cut(r.Header.Get("Authorization"), " ")
			if !strings.EqualFold(scheme, "Bearer") || key == "" {
				unauthorized(w)
				return
			}

			_, err := keys.Validate(key)
			if errors.Is(err, auth.ErrInvalidKey) {
				unauthorized(w)
				return
			}

			if err != nil {
				http.Error(w, "internal server error", http.StatusInternalServerError)
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}

// unauthorized responds with 401 Unauthorized.
//
// Sets the WWW-Authenticate header to indicate a Bearer token is expected.
func unauthorized(w http.ResponseWriter) {
	w.Header().Set("WWW-Authenticate", "Bearer")
	http.Error(w, "Unauthorized", http.StatusUnauthorized)
}
