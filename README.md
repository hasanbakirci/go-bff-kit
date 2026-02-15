# Go BFF Kit

A modern, clean architecture Backend-For-Frontend (BFF) for Go.

## Features

- **Architecture**: Domain-driven design with a clean separation of concerns.
- **Routing**: Centralized routing with Echo framework.
- **Swagger Documentation**: Integrated API documentation with Swagger UI.
- **Graceful Shutdown**: Robust shutdown mechanism handling termination signals.
- **Configuration**: Environment-aware configuration management.
- **CLI**: Cobra integration for command-line commands.
- **Clients**: Resilient HTTP clients using Resty with circuit breaker (Sony/gobreaker) support.
- **Logging**: Structured logging support.
- **Package by Feature**: Services, DTOs, and Handlers organized by domain.

## Getting Started

### Prerequisites

- Go 1.24+

### Installation

```bash
git clone https://github.com/hasanbakirci/go-bff-kit.git
cd go-bff-kit
go mod download
```

### Running the Server

Start the BFF server in development mode:

```bash
go run main.go bff -e dev
```

- API Endpoint: `http://localhost:8080/api/v1`
- **Swagger UI**: `http://localhost:8080/api/v1/swagger/index.html`
- Health Check: `http://localhost:8080/health`

### Running Tests

```bash
go test ./...
```

### Graceful Shutdown

The server supports graceful shutdown. Send a `SIGINT` (Ctrl+C) or `SIGTERM` signal to stop the server properly. It will wait up to 10 seconds for active requests to complete.

## Project Structure

```
├── cmd/                # Entry points (BFF command)
├── docs/               # Swagger documentation
├── internal/
│   ├── bff/            # BFF layer (Handlers, Routes, Config, Response Models)
│   ├── client/         # External API clients (with Circuit Breaker)
│   ├── common/         # Shared types and utilities
│   ├── errorx/         # Custom error handling
│   └── service/        # Domain services and DTOs
│       ├── product/
│       └── user/
├── pkg/                # Public libraries (Logger, Middleware, Test helpers)
└── main.go             # Application entry point
```
