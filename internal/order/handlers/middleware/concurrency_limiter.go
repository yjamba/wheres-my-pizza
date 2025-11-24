package middleware

import (
	"net/http"
	"strconv"
	"time"
)

type ConcurrencyLimiter struct {
	maxConcurrent int
	semaphore     chan struct{}
}

func NewConcurrencyLimiter(maxConcurrent int) *ConcurrencyLimiter {
	return &ConcurrencyLimiter{
		maxConcurrent: maxConcurrent,
		semaphore:     make(chan struct{}, maxConcurrent),
	}
}

func (c *ConcurrencyLimiter) Middleware(next http.HandlerFunc) http.HandlerFunc {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		select {
		case c.semaphore <- struct{}{}:
			defer func() { <-c.semaphore }()
			next.ServeHTTP(w, r)
		default:
			w.Header().Set("Retry-After", strconv.Itoa(int(time.Second.Seconds())))
			http.Error(w, "Too many concurrent requests", http.StatusTooManyRequests)
		}
	})
}

func (c *ConcurrencyLimiter) WrapHandler(h http.HandlerFunc) http.HandlerFunc {
	return c.Middleware(h)
}
