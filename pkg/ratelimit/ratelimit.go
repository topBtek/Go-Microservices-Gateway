package ratelimit

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/redis/go-redis/v9"
	"golang.org/x/time/rate"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// Limiter defines rate limiting interface
type Limiter interface {
	Allow(ctx context.Context, key string) (bool, error)
}

// InMemoryLimiter uses token bucket algorithm
type InMemoryLimiter struct {
	limiters map[string]*rate.Limiter
	rate     rate.Limit
	burst    int
}

// NewInMemoryLimiter creates a new in-memory rate limiter
func NewInMemoryLimiter(rps int, burst int) *InMemoryLimiter {
	return &InMemoryLimiter{
		limiters: make(map[string]*rate.Limiter),
		rate:     rate.Limit(rps),
		burst:    burst,
	}
}

// Allow checks if request is allowed
func (l *InMemoryLimiter) Allow(ctx context.Context, key string) (bool, error) {
	limiter, exists := l.limiters[key]
	if !exists {
		limiter = rate.NewLimiter(l.rate, l.burst)
		l.limiters[key] = limiter
	}
	return limiter.Allow(), nil
}

// RedisLimiter uses Redis for distributed rate limiting
type RedisLimiter struct {
	client *redis.Client
	rate   int
	window time.Duration
}

// NewRedisLimiter creates a new Redis-based rate limiter
func NewRedisLimiter(client *redis.Client, rps int, window time.Duration) *RedisLimiter {
	return &RedisLimiter{
		client: client,
		rate:   rps,
		window: window,
	}
}

// Allow checks if request is allowed using Redis
func (l *RedisLimiter) Allow(ctx context.Context, key string) (bool, error) {
	redisKey := fmt.Sprintf("ratelimit:%s", key)
	
	pipe := l.client.Pipeline()
	incr := pipe.Incr(ctx, redisKey)
	pipe.Expire(ctx, redisKey, l.window)
	_, err := pipe.Exec(ctx)
	if err != nil {
		return false, err
	}

	count := incr.Val()
	return count <= int64(l.rate), nil
}

// UnaryRateLimitInterceptor is a gRPC interceptor for rate limiting
func UnaryRateLimitInterceptor(limiter Limiter, keyExtractor func(context.Context) string) grpc.UnaryServerInterceptor {
	return func(
		ctx context.Context,
		req interface{},
		info *grpc.UnaryServerInfo,
		handler grpc.UnaryHandler,
	) (interface{}, error) {
		// Skip rate limiting for health checks
		if strings.Contains(info.FullMethod, "Health") {
			return handler(ctx, req)
		}

		key := keyExtractor(ctx)
		allowed, err := limiter.Allow(ctx, key)
		if err != nil {
			return nil, status.Errorf(codes.Internal, "rate limit error: %v", err)
		}

		if !allowed {
			return nil, status.Errorf(codes.ResourceExhausted, "rate limit exceeded")
		}

		return handler(ctx, req)
	}
}
