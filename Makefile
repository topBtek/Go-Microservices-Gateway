.PHONY: proto generate build test clean run-gateway run-user run-product docker-build docker-up docker-down

# Generate proto files
proto:
	buf generate

# Generate and format
generate: proto
	go fmt ./...

# Build all services
build: generate
	go build -o bin/gateway ./cmd/gateway
	go build -o bin/user-service ./services/user-service
	go build -o bin/product-service ./services/product-service

# Run tests
test:
	go test -v ./...

# Clean build artifacts
clean:
	rm -rf bin/
	rm -rf gen/

# Run gateway
run-gateway: build
	./bin/gateway

# Run user service
run-user: build
	./bin/user-service

# Run product service
run-product: build
	./bin/product-service

# Docker commands
docker-build:
	docker-compose build

docker-up:
	docker-compose up -d

docker-down:
	docker-compose down

docker-logs:
	docker-compose logs -f

# Install dependencies
deps:
	go mod download
	go install github.com/bufbuild/buf/cmd/buf@latest
	go install google.golang.org/protobuf/cmd/protoc-gen-go@latest
	go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest
	go install github.com/grpc-ecosystem/grpc-gateway/v2/protoc-gen-grpc-gateway@latest
