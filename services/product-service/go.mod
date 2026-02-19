module github.com/yourorg/go-microservices-gateway/services/product-service

go 1.23

replace github.com/yourorg/go-microservices-gateway => ../..

require (
	github.com/yourorg/go-microservices-gateway v0.0.0-00010101000000-000000000000
	github.com/google/uuid v1.6.0
	github.com/rs/zerolog v1.33.0
	go.opentelemetry.io/otel v1.27.0
	go.opentelemetry.io/otel/sdk v1.27.0
	google.golang.org/grpc v1.64.0
	google.golang.org/protobuf v1.34.2
)
