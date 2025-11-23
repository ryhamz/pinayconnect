package ratelimitmw

import (
	"net/http"
	"time"

	"github.com/go-chi/httprate"
)

// DefaultLimiter applies a coarse IP-based rate limit. Tune for production.
func DefaultLimiter() func(http.Handler) http.Handler {
	return httprate.LimitByIP(100, 1*time.Minute)
}
