# Go Microservices Gateway

A production-ready, Kong-style API Gateway built in Go that demonstrates microservices architecture with gRPC for internal communication and REST/JSON APIs exposed to external clients via grpc-gateway.

## 🏗️ Architecture

```
┌─────────────┐
│   Clients   │
│  (REST/JSON)│
└──────┬──────┘
       │
       ▼
┌─────────────────────────────────────┐
│         API Gateway (Port 8080)       │
│  ┌─────────────────────────────────┐ │
│  │  Authentication (JWT)           │ │
│  │  Rate Limiting                  │ │
│  │  Request Logging                │ │
│  │  Metrics (Prometheus)           │ │
│  │  Tracing (OpenTelemetry/Jaeger) │ │
│  └─────────────────────────────────┘ │
│           │              │            │
│           ▼              ▼            │
│    ┌──────────┐   ┌──────────┐      │
│    │gRPC-Gateway│   │gRPC-Gateway│      │
│    │  (REST→gRPC)│   │  (REST→gRPC)│      │
│    └──────────┘   └──────────┘      │
└───────────┬──────────────┬───────────┘
            │              │
            │ (gRPC)       │ (gRPC)
            ▼              ▼
    ┌──────────────┐  ┌──────────────┐
    │ User Service │  │Product Service│
    │  (Port 50051)│  │ (Port 50052) │
    └──────────────┘  └──────────────┘
```

## ✨ Features

- **API Gateway**: Single entry point with routing, authentication, rate limiting, and observability
- **gRPC Internal Communication**: High-performance, type-safe service-to-service communication
- **REST/JSON External APIs**: Automatic REST transcoding from gRPC via grpc-gateway
- **JWT Authentication**: Token-based authentication in the gateway
- **Rate Limiting**: Token bucket algorithm (in-memory) or Redis-based distributed rate limiting
- **Observability**:
  - Structured logging with zerolog
  - Prometheus metrics
  - OpenTelemetry tracing with Jaeger
- **Health Checks**: gRPC and HTTP health check endpoints
- **CORS Support**: Configurable CORS middleware
- **Graceful Shutdown**: Proper cleanup on service termination
- **Docker Support**: Multi-container setup with docker-compose

## 📦 Tech Stack

### Core Dependencies

- **Go 1.23+**: Programming language
- **gRPC**: High-performance RPC framework
- **grpc-gateway/v2**: REST to gRPC transcoding
- **Protocol Buffers**: Data serialization
- **Buf**: Modern protobuf tooling
- **zerolog**: Structured logging
- **Prometheus**: Metrics collection
- **OpenTelemetry**: Distributed tracing
- **JWT**: Authentication tokens
- **Redis**: Distributed rate limiting (optional)

### Services

1. **API Gateway** (`cmd/gateway/`): Main entry point, handles REST requests and forwards to gRPC services
2. **User Service** (`services/user-service/`): User management microservice
3. **Product Service** (`services/product-service/`): Product management microservice

## 🚀 Quick Start

### Prerequisites

- Go 1.23 or later
- Docker and Docker Compose (for containerized deployment)
- Buf CLI (for proto generation): `go install github.com/bufbuild/buf/cmd/buf@latest`

### Local Development

1. **Clone and navigate to the project**:
   ```bash
   cd Go-Microservices-Gateway
   ```

2. **Install dependencies**:
   ```bash
   make deps
   # Or manually:
   go mod download
   go install github.com/bufbuild/buf/cmd/buf@latest
   ```

3. **Generate proto files**:
   ```bash
   make proto
   # Or:
   buf generate
   ```

4. **Build all services**:
   ```bash
   make build
   ```

5. **Start services** (in separate terminals):
   ```bash
   # Terminal 1: User Service
   ./bin/user-service

   # Terminal 2: Product Service
   ./bin/product-service

   # Terminal 3: API Gateway
   ./bin/gateway
   ```

## 📡 API Endpoints

### Authentication

All API endpoints (except health checks) require a JWT token in the `Authorization` header:

```
Authorization: Bearer <your-jwt-token>
```

**Generate a test token**:
```bash
# Using Go script
cd scripts
go run generate-token.go

# Or set JWT_SECRET and run
JWT_SECRET=your-secret go run generate-token.go
```

### Health Check

**GET** `/healthz`

Check gateway and service health.

**Response:**
```json
{
  "status": "ok",
  "user_service": "SERVING",
  "product_service": "SERVING"
}
```

### User Service APIs

#### List Users

**GET** `/api/v1/users`

**Headers:**
```
Authorization: Bearer <token>
```

**Response:**
```json
{
  "users": [
    {
      "id": "1",
      "email": "alice@example.com",
      "name": "Alice",
      "created_at": "2026-01-15T10:30:00Z",
      "updated_at": "2026-01-15T10:30:00Z"
    }
  ]
}
```

#### Get User

**GET** `/api/v1/users/{id}`

**Response:**
```json
{
  "id": "1",
  "email": "alice@example.com",
  "name": "Alice",
  "created_at": "2026-01-15T10:30:00Z",
  "updated_at": "2026-01-15T10:30:00Z"
}
```

#### Create User

**POST** `/api/v1/users`

**Request Body:**
```json
{
  "email": "newuser@example.com",
  "name": "New User"
}
```

**Response:** `201 Created`

#### Update User

**PUT** `/api/v1/users/{id}`

**Request Body:**
```json
{
  "email": "updated@example.com",
  "name": "Updated Name"
}
```

#### Delete User

**DELETE** `/api/v1/users/{id}`

**Response:** `204 No Content`

### Product Service APIs

#### List Products

**GET** `/api/v1/products`

**Response:**
```json
{
  "products": [
    {
      "id": "1",
      "name": "Laptop",
      "description": "High-performance laptop",
      "price": 1299.99,
      "stock": 10,
      "created_at": "2026-01-15T10:30:00Z",
      "updated_at": "2026-01-15T10:30:00Z"
    }
  ]
}
```

#### Get Product

**GET** `/api/v1/products/{id}`

#### Create Product

**POST** `/api/v1/products`

**Request Body:**
```json
{
  "name": "New Product",
  "description": "Product description",
  "price": 99.99,
  "stock": 100
}
```

#### Update Product

**PUT** `/api/v1/products/{id}`

#### Delete Product

**DELETE** `/api/v1/products/{id}`

## 🔧 Configuration

### Environment Variables

**Gateway:**
- `GATEWAY_PORT`: HTTP port (default: 8080)
- `USER_SERVICE`: User service address (default: localhost:50051)
- `PRODUCT_SERVICE`: Product service address (default: localhost:50052)
- `JWT_SECRET`: JWT secret key (default: your-secret-key-change-in-production)
- `RATE_LIMIT_RPS`: Requests per second limit (default: 100)
- `LOG_LEVEL`: Log level (debug, info, warn, error)
- `PRETTY`: Pretty print logs (true/false)

**Services:**
- `PORT`: gRPC port (user: 50051, product: 50052)
- `LOG_LEVEL`: Log level
- `PRETTY`: Pretty print logs

## 📞 Support

- Telegram: https://t.me/topBtek
- Twitter: https://x.com/topBtek
