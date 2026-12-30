package middleware

import (
	"errors"
	"net/http"
	"strings"

	"github.com/Better-HPC/keystone-daemon/auth"
)

type KeyValidator interface {
	Validate(key string) (*auth.APIKey, error)
}

func Authentication(keys KeyValidator) Middleware {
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

func unauthorized(w http.ResponseWriter) {
	w.Header().Set("WWW-Authenticate", "Bearer")
	http.Error(w, "Unauthorized", http.StatusUnauthorized)
}
