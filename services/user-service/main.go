package main

import (
	"context"
	"flag"
	"fmt"
	"net"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"

	"github.com/google/uuid"
	"github.com/rs/zerolog/log"
	"google.golang.org/grpc"
	"google.golang.org/grpc/health"
	"google.golang.org/grpc/health/grpc_health_v1"
	"google.golang.org/protobuf/types/known/emptypb"
	"google.golang.org/protobuf/types/known/timestamppb"

	userv1 "github.com/yourorg/go-microservices-gateway/gen/proto/user/v1"
	"github.com/yourorg/go-microservices-gateway/pkg/logger"
	"github.com/yourorg/go-microservices-gateway/pkg/tracing"
)

var (
	port     = flag.Int("port", 50051, "gRPC server port")
	logLevel = flag.String("log-level", "info", "Log level (debug, info, warn, error)")
	pretty   = flag.Bool("pretty", false, "Pretty print logs")
)

type userService struct {
	userv1.UnimplementedUserServiceServer
	users map[string]*userv1.User
	mu    sync.RWMutex
}

func newUserService() *userService {
	service := &userService{
		users: make(map[string]*userv1.User),
	}

	// Add some example users
	now := timestamppb.Now()
	service.users["1"] = &userv1.User{
		Id:        "1",
		Email:     "alice@example.com",
		Name:      "Alice",
		CreatedAt: now,
		UpdatedAt: now,
	}
	service.users["2"] = &userv1.User{
		Id:        "2",
		Email:     "bob@example.com",
		Name:      "Bob",
		CreatedAt: now,
		UpdatedAt: now,
	}

	return service
}

func (s *userService) ListUsers(ctx context.Context, req *userv1.ListUsersRequest) (*userv1.ListUsersResponse, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	users := make([]*userv1.User, 0, len(s.users))
	for _, user := range s.users {
		users = append(users, user)
	}

	return &userv1.ListUsersResponse{
		Users: users,
	}, nil
}

func (s *userService) GetUser(ctx context.Context, req *userv1.GetUserRequest) (*userv1.User, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	user, exists := s.users[req.Id]
	if !exists {
		return nil, fmt.Errorf("user not found: %s", req.Id)
	}

	return user, nil
}

func (s *userService) CreateUser(ctx context.Context, req *userv1.CreateUserRequest) (*userv1.User, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	now := timestamppb.Now()
	user := &userv1.User{
		Id:        uuid.New().String(),
		Email:     req.Email,
		Name:      req.Name,
		CreatedAt: now,
		UpdatedAt: now,
	}

	s.users[user.Id] = user
	return user, nil
}

func (s *userService) UpdateUser(ctx context.Context, req *userv1.UpdateUserRequest) (*userv1.User, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	user, exists := s.users[req.Id]
	if !exists {
		return nil, fmt.Errorf("user not found: %s", req.Id)
	}

	if req.Email != "" {
		user.Email = req.Email
	}
	if req.Name != "" {
		user.Name = req.Name
	}
	user.UpdatedAt = timestamppb.Now()

	return user, nil
}

func (s *userService) DeleteUser(ctx context.Context, req *userv1.DeleteUserRequest) (*emptypb.Empty, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, exists := s.users[req.Id]; !exists {
		return nil, fmt.Errorf("user not found: %s", req.Id)
	}

	delete(s.users, req.Id)
	return &emptypb.Empty{}, nil
}

func (s *userService) Health(ctx context.Context, req *emptypb.Empty) (*userv1.HealthResponse, error) {
	return &userv1.HealthResponse{Status: "healthy"}, nil
}

func main() {
	flag.Parse()

	logger.Init(*logLevel, *pretty)
	log.Info().Msg("Starting user service...")

	// Initialize tracing
	if err := tracing.Init("user-service", ""); err != nil {
		log.Warn().Err(err).Msg("Failed to initialize tracing")
	}

	lis, err := net.Listen("tcp", fmt.Sprintf(":%d", *port))
	if err != nil {
		log.Fatal().Err(err).Msg("Failed to listen")
	}

	s := grpc.NewServer()

	// Register health check
	healthServer := health.NewServer()
	grpc_health_v1.RegisterHealthServer(s, healthServer)
	healthServer.SetServingStatus("", grpc_health_v1.HealthCheckResponse_SERVING)

	// Register user service
	userSvc := newUserService()
	userv1.RegisterUserServiceServer(s, userSvc)

	// Graceful shutdown
	go func() {
		sigint := make(chan os.Signal, 1)
		signal.Notify(sigint, os.Interrupt, syscall.SIGTERM)
		<-sigint

		log.Info().Msg("Shutting down gracefully...")
		healthServer.SetServingStatus("", grpc_health_v1.HealthCheckResponse_NOT_SERVING)

		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()

		stopped := make(chan struct{})
		go func() {
			s.GracefulStop()
			close(stopped)
		}()

		select {
		case <-stopped:
			log.Info().Msg("Server stopped")
		case <-ctx.Done():
			log.Warn().Msg("Forced shutdown")
			s.Stop()
		}
	}()

	log.Info().Int("port", *port).Msg("User service listening")
	if err := s.Serve(lis); err != nil {
		log.Fatal().Err(err).Msg("Failed to serve")
	}
}
