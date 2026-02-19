package main

import (
	"context"
	"flag"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/grpc-ecosystem/grpc-gateway/v2/runtime"
	"github.com/julienschmidt/httprouter"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"github.com/rs/cors"
	"github.com/rs/zerolog/log"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/health/grpc_health_v1"

	productv1 "github.com/yourorg/go-microservices-gateway/gen/proto/product/v1"
	userv1 "github.com/yourorg/go-microservices-gateway/gen/proto/user/v1"
	"github.com/yourorg/go-microservices-gateway/pkg/auth"
	"github.com/yourorg/go-microservices-gateway/pkg/logger"
	"github.com/yourorg/go-microservices-gateway/pkg/metrics"
	"github.com/yourorg/go-microservices-gateway/pkg/ratelimit"
	"github.com/yourorg/go-microservices-gateway/pkg/tracing"
)

var (
	gatewayPort     = flag.Int("gateway-port", 8080, "Gateway HTTP port")
	userServiceAddr = flag.String("user-service", "localhost:50051", "User service address")
	productServiceAddr = flag.String("product-service", "localhost:50052", "Product service address")
	jwtSecret       = flag.String("jwt-secret", "your-secret-key-change-in-production", "JWT secret key")
	rateLimitRPS    = flag.Int("rate-limit-rps", 100, "Rate limit requests per second")
	logLevel        = flag.String("log-level", "info", "Log level")
	pretty          = flag.Bool("pretty", false, "Pretty print logs")
)

func main() {
	flag.Parse()

	logger.Init(*logLevel, *pretty)
	log.Info().Msg("Starting API Gateway...")

	// Initialize tracing
	if err := tracing.Init("api-gateway", ""); err != nil {
		log.Warn().Err(err).Msg("Failed to initialize tracing")
	}

	// Create gRPC connections
	userConn, err := grpc.NewClient(*userServiceAddr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		log.Fatal().Err(err).Msg("Failed to connect to user service")
	}
	defer userConn.Close()

	productConn, err := grpc.NewClient(*productServiceAddr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		log.Fatal().Err(err).Msg("Failed to connect to product service")
	}
	defer productConn.Close()

	// Create gRPC Gateway mux
	gwMux := runtime.NewServeMux()

	// Register services
	ctx := context.Background()
	if err := userv1.RegisterUserServiceHandler(ctx, gwMux, userConn); err != nil {
		log.Fatal().Err(err).Msg("Failed to register user service handler")
	}

	if err := productv1.RegisterProductServiceHandler(ctx, gwMux, productConn); err != nil {
		log.Fatal().Err(err).Msg("Failed to register product service handler")
	}

	// Create HTTP router
	router := httprouter.New()

	// Health check endpoint
	router.GET("/healthz", func(w http.ResponseWriter, r *http.Request, _ httprouter.Params) {
		// Check gRPC health
		userHealth := grpc_health_v1.NewHealthClient(userConn)
		productHealth := grpc_health_v1.NewHealthClient(productConn)

		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()

		userStatus := "unknown"
		if resp, err := userHealth.Check(ctx, &grpc_health_v1.HealthCheckRequest{}); err == nil {
			userStatus = resp.Status.String()
		}

		productStatus := "unknown"
		if resp, err := productHealth.Check(ctx, &grpc_health_v1.HealthCheckRequest{}); err == nil {
			productStatus = resp.Status.String()
		}

		w.Header().Set("Content-Type", "application/json")
		fmt.Fprintf(w, `{"status":"ok","user_service":"%s","product_service":"%s"}`, userStatus, productStatus)
	})

	// Metrics endpoint
	router.Handler("GET", "/metrics", promhttp.Handler())

	// API routes with authentication middleware
	router.Handler("GET", "/api/v1/*path", authMiddleware(gwMux))
	router.Handler("POST", "/api/v1/*path", authMiddleware(gwMux))
	router.Handler("PUT", "/api/v1/*path", authMiddleware(gwMux))
	router.Handler("DELETE", "/api/v1/*path", authMiddleware(gwMux))

	// CORS middleware
	c := cors.New(cors.Options{
		AllowedOrigins: []string{"*"},
		AllowedMethods: []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowedHeaders: []string{"*"},
	})

	// Rate limiter
	limiter := ratelimit.NewInMemoryLimiter(*rateLimitRPS, *rateLimitRPS*2)

	// Create HTTP server with middleware
	handler := c.Handler(
		metricsMiddleware(
			loggingMiddleware(
				rateLimitMiddleware(limiter, router),
			),
		),
	)

	srv := &http.Server{
		Addr:         fmt.Sprintf(":%d", *gatewayPort),
		Handler:      handler,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	// Graceful shutdown
	go func() {
		sigint := make(chan os.Signal, 1)
		signal.Notify(sigint, os.Interrupt, syscall.SIGTERM)
		<-sigint

		log.Info().Msg("Shutting down gracefully...")

		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()

		if err := srv.Shutdown(ctx); err != nil {
			log.Error().Err(err).Msg("Server shutdown error")
		} else {
			log.Info().Msg("Server stopped")
		}
	}()

	log.Info().Int("port", *gatewayPort).Msg("API Gateway listening")
	if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatal().Err(err).Msg("Failed to start server")
	}
}

// authMiddleware validates JWT tokens
func authMiddleware(next http.Handler) http.Handler {
	validator := auth.NewJWTValidator(*jwtSecret)

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Skip auth for health checks
		if strings.HasPrefix(r.URL.Path, "/healthz") || strings.HasPrefix(r.URL.Path, "/metrics") {
			next.ServeHTTP(w, r)
			return
		}

		authHeader := r.Header.Get("Authorization")
		if authHeader == "" {
			http.Error(w, `{"error":"missing authorization header"}`, http.StatusUnauthorized)
			return
		}

		tokenString, err := auth.ExtractTokenFromHeader(authHeader)
		if err != nil {
			http.Error(w, fmt.Sprintf(`{"error":"%v"}`, err), http.StatusUnauthorized)
			return
		}

		_, err = validator.ValidateToken(tokenString)
		if err != nil {
			http.Error(w, fmt.Sprintf(`{"error":"invalid token: %v"}`, err), http.StatusUnauthorized)
			return
		}

		next.ServeHTTP(w, r)
	})
}

// rateLimitMiddleware applies rate limiting
func rateLimitMiddleware(limiter ratelimit.Limiter, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Extract client IP as rate limit key
		clientIP := r.RemoteAddr
		if forwarded := r.Header.Get("X-Forwarded-For"); forwarded != "" {
			clientIP = strings.Split(forwarded, ",")[0]
		}

		allowed, err := limiter.Allow(r.Context(), clientIP)
		if err != nil {
			log.Error().Err(err).Msg("Rate limit error")
			http.Error(w, `{"error":"rate limit error"}`, http.StatusInternalServerError)
			return
		}

		if !allowed {
			http.Error(w, `{"error":"rate limit exceeded"}`, http.StatusTooManyRequests)
			return
		}

		next.ServeHTTP(w, r)
	})
}

// loggingMiddleware logs HTTP requests
func loggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()

		// Create response writer wrapper to capture status code
		rw := &responseWriter{ResponseWriter: w, statusCode: http.StatusOK}

		next.ServeHTTP(rw, r)

		duration := time.Since(start)
		log.Info().
			Str("method", r.Method).
			Str("path", r.URL.Path).
			Int("status", rw.statusCode).
			Dur("duration", duration).
			Str("ip", r.RemoteAddr).
			Msg("HTTP request")
	})
}

// metricsMiddleware records Prometheus metrics
func metricsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()

		rw := &responseWriter{ResponseWriter: w, statusCode: http.StatusOK}
		next.ServeHTTP(rw, r)

		duration := time.Since(start)
		metrics.HTTPRequestDuration.WithLabelValues(r.Method, r.URL.Path, fmt.Sprintf("%d", rw.statusCode)).Observe(duration.Seconds())
		metrics.HTTPRequestTotal.WithLabelValues(r.Method, r.URL.Path, fmt.Sprintf("%d", rw.statusCode)).Inc()
	})
}

type responseWriter struct {
	http.ResponseWriter
	statusCode int
}

func (rw *responseWriter) WriteHeader(code int) {
	rw.statusCode = code
	rw.ResponseWriter.WriteHeader(code)
}
