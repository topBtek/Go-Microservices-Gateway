# Quick Start Guide

## Prerequisites

- Go 1.23+
- Docker & Docker Compose (optional, for containerized deployment)
- Buf CLI: `go install github.com/bufbuild/buf/cmd/buf@latest`

## Step 1: Install Dependencies

```bash
go mod download
```

## Step 2: Generate Proto Files

```bash
buf generate
```

Or using Make:
```bash
make proto
```

## Step 3: Build Services

```bash
make build
```

This will create binaries in the `bin/` directory:
- `bin/gateway`
- `bin/user-service`
- `bin/product-service`

## Step 4: Start Services

### Option A: Run Locally

Terminal 1 - User Service:
```bash
./bin/user-service
```

Terminal 2 - Product Service:
```bash
./bin/product-service
```

Terminal 3 - API Gateway:
```bash
./bin/gateway
```

### Option B: Docker Compose

```bash
docker-compose up --build
```

## Step 5: Test the API

1. **Generate a JWT token**:
   ```bash
   cd scripts
   go run generate-token.go
   ```

2. **Test health check** (no auth required):
   ```bash
   curl http://localhost:8080/healthz
   ```

3. **Test user API** (with auth):
   ```bash
   TOKEN=$(cd scripts && go run generate-token.go | cut -d' ' -f2)
   curl -H "Authorization: Bearer $TOKEN" http://localhost:8080/api/v1/users
   ```

4. **Test product API**:
   ```bash
   curl -H "Authorization: Bearer $TOKEN" http://localhost:8080/api/v1/products
   ```

## Troubleshooting

### Proto Generation Fails

Make sure you have buf installed:
```bash
go install github.com/bufbuild/buf/cmd/buf@latest
```

### Services Can't Connect

- Check that services are running on correct ports
- User service: 50051
- Product service: 50052
- Gateway: 8080

### Authentication Fails

- Make sure you're using the correct JWT secret
- Default secret: `your-secret-key-change-in-production`
- Generate token with matching secret:
  ```bash
  JWT_SECRET=your-secret-key-change-in-production go run scripts/generate-token.go
  ```

## Next Steps

- Read the full [README.md](README.md) for detailed documentation
- Check out the API endpoints documentation
- Explore observability features (metrics, tracing, logging)
