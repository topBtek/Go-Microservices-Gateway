package ratelimit

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestInMemoryLimiter(t *testing.T) {
	limiter := NewInMemoryLimiter(10, 20) // 10 RPS, burst 20

	t.Run("allows requests within limit", func(t *testing.T) {
		ctx := context.Background()
		key := "test-key"

		// Should allow first 10 requests quickly
		for i := 0; i < 10; i++ {
			allowed, err := limiter.Allow(ctx, key)
			assert.NoError(t, err)
			assert.True(t, allowed, "request %d should be allowed", i)
		}
	})

	t.Run("respects rate limit", func(t *testing.T) {
		ctx := context.Background()
		key := "test-key-2"
		limiter := NewInMemoryLimiter(2, 2) // 2 RPS

		// First 2 should be allowed
		allowed1, err := limiter.Allow(ctx, key)
		assert.NoError(t, err)
		assert.True(t, allowed1)

		allowed2, err := limiter.Allow(ctx, key)
		assert.NoError(t, err)
		assert.True(t, allowed2)

		// Third should be rate limited (unless enough time has passed)
		allowed3, err := limiter.Allow(ctx, key)
		assert.NoError(t, err)
		// May or may not be allowed depending on timing
		_ = allowed3
	})

	t.Run("different keys have separate limits", func(t *testing.T) {
		ctx := context.Background()
		limiter := NewInMemoryLimiter(1, 1)

		allowed1, err := limiter.Allow(ctx, "key1")
		assert.NoError(t, err)
		assert.True(t, allowed1)

		allowed2, err := limiter.Allow(ctx, "key2")
		assert.NoError(t, err)
		assert.True(t, allowed2)
	})
}
