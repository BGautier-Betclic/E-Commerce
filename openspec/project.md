# Project Context

## Purpose

E-Commerce microservices platform developed for the **5th Vibe Coding session at Sfeir Bordeaux**. The goal is to create and run multiple microservices and web applications, then complete a first order from product browsing to delivery. This is a hands-on workshop demonstrating modern microservices architecture with event-driven patterns.

### Key Objectives

- Demonstrate microservices architecture with bounded contexts
- Showcase REST API + Kafka event-driven communication
- Enable distributed deployment across multiple machines (network demo)
- Provide a realistic e-commerce workflow (browse → order → pay → ship)

## Tech Stack

### Frontend Applications

- **SvelteKit 2** - Full-stack framework with SSR and routing
- **Svelte 5** - With Svelte runes ($state, $derived, $effect)
- **TypeScript** - Type-safe development
- **Tailwind CSS 4** - Utility-first CSS framework
- **Vite 7** - Fast build tool

### Backend Services

- **Go 1.22+** - Simple, fast, and built for microservices
- **Echo** - High-performance HTTP framework
- **REST API** - HTTP/1.1 with JSON (OpenAPI specifications)
- **In-Memory Storage** - Each service maintains its own data (sync.Map or slices)
- **OpenAPI** - API documentation and contracts
- **franz-go** - High-performance Kafka client for Go

### Messaging & Events

- **Apache Kafka 4.0.0** (KRaft mode) - Asynchronous event bus
- **JSON Schema** - Event payload validation
- **Kafka UI** - Visual monitoring (port 8090)

### Infrastructure

- **Docker** - Containerization for all services
- **Traefik v3.0** - API Gateway / Reverse proxy
- **Docker Compose** - Orchestration

## Project Conventions

### Code Style

#### TypeScript/Svelte (Frontend)

- **ES Modules** - Use `type: "module"` in package.json
- **File naming** - kebab-case for files, PascalCase for Svelte components
- **Prettier** - Code formatting with svelte and tailwind plugins
- **Type safety** - Full TypeScript with interfaces for API contracts

#### Go (Backend Services)

- **Go 1.24+** - Use latest stable version
- **Module naming** - `github.com/sfeir/ecommerce/<service>` (or local module path)
- **gofmt** - Standard Go formatting (enforced)
- **Project layout** - Flat structure for simple services

##### Go Service Structure

```
services/<service-name>/
├── main.go              # Entry point, server setup
├── handlers.go          # HTTP handlers (Echo)
├── models.go            # Data structures
├── store.go             # In-memory storage
├── kafka.go             # Kafka producer/consumer (if needed)
├── go.mod               # Go module definition
├── go.sum               # Dependencies lock
├── Dockerfile           # Container build
└── doc/
    └── openapi.yaml     # API specification
```

##### Go Conventions

```go
// Naming: PascalCase for exports, camelCase for private
type Product struct {
    ID          string  `json:"id"`
    Name        string  `json:"name"`
    Description string  `json:"description"`
    Price       float64 `json:"price"`
}

// Error handling: Always check errors explicitly
func (s *Store) GetProduct(id string) (*Product, error) {
    product, ok := s.products.Load(id)
    if !ok {
        return nil, ErrProductNotFound
    }
    return product.(*Product), nil
}

// HTTP handlers with Echo
func (h *Handler) GetProducts(c echo.Context) error {
    products := h.store.ListProducts()
    return c.JSON(http.StatusOK, products)
}
```

##### Recommended Go Dependencies

```go
// go.mod example
module github.com/sfeir/ecommerce/cataloging

go 1.22

require (
    github.com/labstack/echo/v4 v4.12.0    // HTTP framework
    github.com/twmb/franz-go v1.16.0       // Kafka client
    github.com/google/uuid v1.6.0          // UUID generation
    github.com/rs/cors v1.11.0             // CORS middleware
)
```

#### Services Configuration (Frontend)

```typescript
// Service URLs follow this pattern
export const SERVICES = {
  PROFILING: 'localhost:9001',
  CATALOGING: 'localhost:9002',
  ORDERING: 'localhost:9003',
  PAYING: 'localhost:9004',
  SHIPPING: 'localhost:9005',
};
```

### Architecture Patterns

#### Database per Service

- Each microservice owns its own in-memory database
- Complete data isolation between services
- No direct database sharing (bounded contexts)

#### Event-Driven Architecture

- Asynchronous communication via Kafka topics
- Events: `payment.events`, `shipping.events`
- Temporal decoupling between services

#### Communication Patterns

- **Synchronous**: REST API for client-to-service communication
- **Asynchronous**: Kafka events for service-to-service coordination
- **Direct calls**: Frontends call microservices directly (no BFF pattern for business logic)

#### Service Boundaries

| Service    | Port | Responsibility                               |
| ---------- | ---- | -------------------------------------------- |
| PROFILING  | 9001 | User profiles (email/password)               |
| CATALOGING | 9002 | Product catalog (name, description, price)   |
| ORDERING   | 9003 | Order lifecycle management                   |
| PAYING     | 9004 | Payment processing (always succeeds in demo) |
| SHIPPING   | 9005 | Delivery lifecycle management                |

### Testing Strategy

- **No automated tests** - Workshop context, focus on demonstration
- **Manual API testing** - Use Swagger UI, Postman, or Insomnia to test endpoints
- **Smoke testing** - Validate full workflow (browse → order → pay → ship) manually

### Git Workflow

- **Feature branches** - For new capabilities
- **Conventional commits** - Recommended for clarity
- **Single repo** - Monorepo structure for services and frontends

## Domain Context

### E-Commerce Domain

#### Order Lifecycle States

```
CREATED → ORDERED → PAID/PREPARING → SENT → DELIVERED
                  ↘ CANCELLED
```

#### Key Domain Events

1. **PaymentValidated** - Emitted by PAYING when payment succeeds
   - Consumed by ORDERING (status update) and SHIPPING (initiate delivery)
2. **ShipmentSent** - Emitted by SHIPPING when package is dispatched
   - Consumed by ORDERING (status update)

### User Types

- **Customer** (Front-Office) - Browse, order, pay
- **Admin** (Back-Office) - Manage products, process shipments

### Authentication

- Simple email/password authentication
- JWT tokens for session management
- No 2FA or OAuth (workshop simplification)

## Important Constraints

### Workshop Constraints

- **Simplified auth** - No strong authentication required
- **In-memory storage** - Data is ephemeral (lost on restart)
- **Always-success payments** - PAYING service always approves

### Technical Constraints

- **Port assignments** - Services must use assigned ports (9001-9005)
- **Docker networking** - Services communicate via `e-commerce-network`
- **Kafka IP announcement** - External access requires HOST_IP configuration

### Network Access

- Traefik routes: `localhost/api/<service>` → service port
- Admin subdomain: `admin.localhost` → Back-Office
- Requires `/etc/hosts` entry for `admin.localhost`

## External Dependencies

### Infrastructure Services

| Service           | URL                        | Purpose          |
| ----------------- | -------------------------- | ---------------- |
| Traefik           | `localhost:80`             | API Gateway      |
| Traefik Dashboard | `localhost:8080/dashboard` | Monitoring       |
| Kafka Broker      | `localhost:9092`           | Message broker   |
| Kafka UI          | `localhost:8090`           | Kafka monitoring |

### API Contracts

- OpenAPI specs located in `services/<service>/doc/` directories
- AsyncAPI spec for Kafka events in `apis.md`

### Kafka Topics

- `payment.events` - Payment validation events
- `shipping.events` - Shipment status events

## Directory Structure

```
E-Commerce/
├── openspec/              # OpenSpec configuration
│   ├── project.md         # This file
│   ├── AGENTS.md          # AI assistant instructions
│   ├── specs/             # Current specifications
│   └── changes/           # Change proposals
├── services/              # Go microservices
│   ├── cataloging/        # CATALOGING service (Go)
│   │   ├── main.go
│   │   ├── handlers.go
│   │   ├── models.go
│   │   ├── store.go
│   │   ├── go.mod
│   │   ├── Dockerfile
│   │   └── doc/openapi.yaml
│   ├── ordering/          # ORDERING service (Go)
│   ├── paying/            # PAYING service (Go)
│   ├── profiling/         # PROFILING service (Go)
│   └── shipping/          # SHIPPING service (Go)
├── sites/                 # Frontend applications
│   ├── front-office/      # Customer-facing app (SvelteKit)
│   └── back-office/       # Admin app (SvelteKit)
├── traefik/               # Traefik configuration
├── docker-compose.yml     # Infrastructure orchestration
├── apis.md                # API specifications (OpenAPI + AsyncAPI)
├── architecture.md        # Architecture documentation
└── start.sh               # Launch script
```

## Running the Project

### Quick Start

```bash
./start.sh
```

### Running a Go Service (Development)

```bash
# Navigate to service directory
cd services/cataloging

# Download dependencies
go mod tidy

# Run the service
go run .

# Or build and run
go build -o cataloging .
./cataloging
```

### Building Go Services with Docker

```bash
# Build a single service
docker build -t cataloging:latest services/cataloging/

# Run with Docker
docker run -p 9002:9002 cataloging:latest

# Or via Docker Compose (when services are added)
docker compose up -d cataloging
```

### Access Points

- **Front-Office**: http://localhost
- **Back-Office**: http://admin.localhost
- **Traefik Dashboard**: http://localhost:8080/dashboard
- **Kafka UI**: http://localhost:8090
- **APIs**: http://localhost/api/<service>/...

### Cleanup

```bash
docker compose down       # Stop services
docker compose down -v    # Stop and remove volumes
```
