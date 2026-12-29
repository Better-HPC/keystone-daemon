package middleware

import (
	"net"
	"net/http"
	"sync"
	"time"
)

type clientCounter struct {
	count int
	reset time.Time
}

type rateLimiter struct {
	mu      sync.Mutex
	clients map[string]*clientCounter
	limit   int
}

// Limiting allows each client host at most limit requests per second.
// A limit of zero disables rate limiting.
func Limiting(limit int) Middleware {
	if limit == 0 {
		return func(next http.Handler) http.Handler { return next }
	}

	l := &rateLimiter{
		clients: make(map[string]*clientCounter),
		limit:   limit,
	}

	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			host, _, err := net.SplitHostPort(r.RemoteAddr)
			if err != nil {
				host = r.RemoteAddr
			}

			now := time.Now()

			l.mu.Lock()

			client, ok := l.clients[host]
			if !ok || !now.Before(client.reset) {
				client = &clientCounter{
					reset: now.Add(time.Second),
				}
				l.clients[host] = client
			}

			if client.count >= l.limit {
				l.mu.Unlock()
				http.Error(w, "Too Many Requests", http.StatusTooManyRequests)
				return
			}

			client.count++
			l.mu.Unlock()

			next.ServeHTTP(w, r)
		})
	}
}
