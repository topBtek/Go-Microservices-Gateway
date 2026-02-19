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

	productv1 "github.com/yourorg/go-microservices-gateway/gen/proto/product/v1"
	"github.com/yourorg/go-microservices-gateway/pkg/logger"
	"github.com/yourorg/go-microservices-gateway/pkg/tracing"
)

var (
	port     = flag.Int("port", 50052, "gRPC server port")
	logLevel = flag.String("log-level", "info", "Log level (debug, info, warn, error)")
	pretty   = flag.Bool("pretty", false, "Pretty print logs")
)

type productService struct {
	productv1.UnimplementedProductServiceServer
	products map[string]*productv1.Product
	mu       sync.RWMutex
}

func newProductService() *productService {
	service := &productService{
		products: make(map[string]*productv1.Product),
	}

	// Add some example products
	now := timestamppb.Now()
	service.products["1"] = &productv1.Product{
		Id:          "1",
		Name:        "Laptop",
		Description: "High-performance laptop",
		Price:       1299.99,
		Stock:       10,
		CreatedAt:   now,
		UpdatedAt:   now,
	}
	service.products["2"] = &productv1.Product{
		Id:          "2",
		Name:        "Mouse",
		Description: "Wireless mouse",
		Price:       29.99,
		Stock:       50,
		CreatedAt:   now,
		UpdatedAt:   now,
	}

	return service
}

func (s *productService) ListProducts(ctx context.Context, req *productv1.ListProductsRequest) (*productv1.ListProductsResponse, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	products := make([]*productv1.Product, 0, len(s.products))
	for _, product := range s.products {
		products = append(products, product)
	}

	return &productv1.ListProductsResponse{
		Products: products,
	}, nil
}

func (s *productService) GetProduct(ctx context.Context, req *productv1.GetProductRequest) (*productv1.Product, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	product, exists := s.products[req.Id]
	if !exists {
		return nil, fmt.Errorf("product not found: %s", req.Id)
	}

	return product, nil
}

func (s *productService) CreateProduct(ctx context.Context, req *productv1.CreateProductRequest) (*productv1.Product, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	now := timestamppb.Now()
	product := &productv1.Product{
		Id:          uuid.New().String(),
		Name:        req.Name,
		Description: req.Description,
		Price:       req.Price,
		Stock:       req.Stock,
		CreatedAt:   now,
		UpdatedAt:   now,
	}

	s.products[product.Id] = product
	return product, nil
}

func (s *productService) UpdateProduct(ctx context.Context, req *productv1.UpdateProductRequest) (*productv1.Product, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	product, exists := s.products[req.Id]
	if !exists {
		return nil, fmt.Errorf("product not found: %s", req.Id)
	}

	if req.Name != "" {
		product.Name = req.Name
	}
	if req.Description != "" {
		product.Description = req.Description
	}
	if req.Price > 0 {
		product.Price = req.Price
	}
	if req.Stock >= 0 {
		product.Stock = req.Stock
	}
	product.UpdatedAt = timestamppb.Now()

	return product, nil
}

func (s *productService) DeleteProduct(ctx context.Context, req *productv1.DeleteProductRequest) (*emptypb.Empty, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, exists := s.products[req.Id]; !exists {
		return nil, fmt.Errorf("product not found: %s", req.Id)
	}

	delete(s.products, req.Id)
	return &emptypb.Empty{}, nil
}

func (s *productService) Health(ctx context.Context, req *emptypb.Empty) (*productv1.HealthResponse, error) {
	return &productv1.HealthResponse{Status: "healthy"}, nil
}

func main() {
	flag.Parse()

	logger.Init(*logLevel, *pretty)
	log.Info().Msg("Starting product service...")

	// Initialize tracing
	if err := tracing.Init("product-service", ""); err != nil {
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

	// Register product service
	productSvc := newProductService()
	productv1.RegisterProductServiceServer(s, productSvc)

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

	log.Info().Int("port", *port).Msg("Product service listening")
	if err := s.Serve(lis); err != nil {
		log.Fatal().Err(err).Msg("Failed to serve")
	}
}
