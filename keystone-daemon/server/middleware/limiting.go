package middleware

import (
	"net"
	"net/http"
	"sync"
	"time"
)

// clientCounter counts the HTTP requests made by a client in a time window.
type clientCounter struct {
	count int
	reset time.Time
}

// rateLimiter holds the rate limiting state shared between requests.
type rateLimiter struct {
	mu      sync.Mutex
	clients map[string]*clientCounter
	limit   int
}

// Limiting is an HTTP middleware that limits the number of requests per second.
//
// Requests are counted per client over a one-second window. Any requests
// exceeding the per-second limit are rejected with a 429 Too Many Requests
// error. Clients are identified using their remote address. A limit of zero
// disables rate limiting.
func Limiting(limit int) Middleware {
	// Short circuit if rate limiting is disabled
	if limit == 0 {
		return func(next http.Handler) http.Handler { return next }
	}

	// Initialize storage for rate limiting state
	// This is defined outside the handler function so data
	// persists outside the request/response lifecycle
	limiter := &rateLimiter{
		clients: make(map[string]*clientCounter),
		limit:   limit,
	}

	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// Parse the client address
			host, _, err := net.SplitHostPort(r.RemoteAddr)
			if err != nil {
				// Fall back to the full address if it cannot be split
				host = r.RemoteAddr
			}

			// Lock the limiter to avoid race conditions between concurrent requests
			limiter.mu.Lock()
			now := time.Now()

			client, ok := limiter.clients[host]

			// Start a tracking window for new clients and expired windows
			if !ok || !now.Before(client.reset) {
				client = &clientCounter{
					reset: now.Add(time.Second),
				}

				limiter.clients[host] = client
			}

			// Reject the request if the client has reached the limit
			if client.count >= limiter.limit {
				limiter.mu.Unlock()
				http.Error(w, "Too Many Requests", http.StatusTooManyRequests)
				return
			}

			// Increment the request count and unlock the handler
			client.count++
			limiter.mu.Unlock()

			next.ServeHTTP(w, r)
		})
	}
}
