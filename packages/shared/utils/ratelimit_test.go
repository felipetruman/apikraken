package utils

import (
	"context"
	"strings"
	"testing"
	"time"
)

func TestHostRateLimiter(t *testing.T) {
	limiter := NewHostRateLimiter(10) // 10 requests per second

	t.Run("Allow", func(t *testing.T) {
		// First request should be allowed
		if !limiter.Allow("host1") {
			t.Error("First request should be allowed")
		}
	})

	t.Run("Wait", func(t *testing.T) {
		ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
		defer cancel()

		// Make many requests to exhaust burst
		for i := 0; i < 20; i++ {
			limiter.Allow("host2")
		}

		// Next request should wait or timeout
		err := limiter.Wait(ctx, "host2")
		if err != nil {
			if err != context.DeadlineExceeded && !strings.Contains(err.Error(), "would exceed") {
				t.Errorf("Unexpected error: %v", err)
			}
		}
	})

	t.Run("GetLimiter", func(t *testing.T) {
		l := limiter.GetLimiter("host3")
		if l == nil {
			t.Error("GetLimiter returned nil")
		}
	})

	t.Run("Per-host isolation", func(t *testing.T) {
		// Exhaust host4 but host5 should still work
		for i := 0; i < 20; i++ {
			limiter.Allow("host4")
		}

		// host5 should still allow requests
		if !limiter.Allow("host5") {
			t.Error("Host5 should not be affected by host4's rate limit")
		}
	})
}
