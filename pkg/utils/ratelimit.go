package utils

import (
	"context"
	"sync"

	"golang.org/x/time/rate"
)

// HostRateLimiter manages per-host rate limiting.
type HostRateLimiter struct {
	limiters sync.Map
	rate     rate.Limit
	burst    int
}

// NewHostRateLimiter creates a rate limiter with specified requests per second.
func NewHostRateLimiter(reqPerSec float64) *HostRateLimiter {
	return &HostRateLimiter{
		rate:  rate.Limit(reqPerSec),
		burst: int(reqPerSec) + 1,
	}
}

// Wait blocks until the request for the given host is allowed.
func (h *HostRateLimiter) Wait(ctx context.Context, host string) error {
	limiter, _ := h.limiters.LoadOrStore(host, rate.NewLimiter(h.rate, h.burst))
	return limiter.(*rate.Limiter).Wait(ctx)
}

// Allow checks if a request is allowed immediately without waiting.
func (h *HostRateLimiter) Allow(host string) bool {
	limiter, _ := h.limiters.LoadOrStore(host, rate.NewLimiter(h.rate, h.burst))
	return limiter.(*rate.Limiter).Allow()
}

// GetLimiter returns the rate limiter for a specific host.
func (h *HostRateLimiter) GetLimiter(host string) *rate.Limiter {
	limiter, _ := h.limiters.LoadOrStore(host, rate.NewLimiter(h.rate, h.burst))
	return limiter.(*rate.Limiter)
}

// Cleanup removes rate limiters that haven't been used recently.
// Note: This is a simplified version; in production, track last access time.
func (h *HostRateLimiter) Cleanup() {
	// In a full implementation, we'd track last access and remove stale entries
	// For now, we keep all limiters to avoid complex TTL tracking
}
