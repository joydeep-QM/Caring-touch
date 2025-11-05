# Caring Touch - Healthcare Platform MVP

A modular monolith healthcare platform built with Go, designed to scale from a single server to microservices as needed.

## Overview

Caring Touch is a comprehensive healthcare management system that provides:

- **Patient Management**: Patient profiles, health records, appointment booking
- **Doctor Portal**: EHR, consultations, prescriptions, scheduling
- **Scheduling**: Appointment booking and availability management
- **Clinical**: Electronic Health Records, prescriptions, consultations
- **Payments**: Payment processing via Razorpay
- **Notifications**: SMS, Email, and Push notifications
- **ABDM Integration**: ABHA linking and health record sharing

## Architecture

This project follows a **modular monolith** architecture:

- ✅ Single codebase for faster development
- ✅ Clear module boundaries for future microservices migration
- ✅ In-process event bus for inter-module communication
- ✅ Shared infrastructure for database, cache, logging
- ✅ Easy to deploy and maintain

### Project Structure

```
caring-touch/
├── cmd/
│   ├── api/           # HTTP API server
│   └── worker/        # Background job processor
├── internal/
│   ├── modules/       # Domain modules (bounded contexts)
│   │   ├── auth/
│   │   ├── scheduling/
│   │   ├── clinical/
│   │   ├── patient/
│   │   ├── payment/
│   │   └── notification/
│   └── shared/        # Shared infrastructure
│       ├── database/
│       ├── cache/
│       ├── events/
│       ├── logger/
│       └── config/
├── migrations/        # Database migrations
├── docker/           # Docker configuration
└── scripts/          # Utility scripts
```

## Tech Stack

- **Language**: Go 1.22+
- **Web Framework**: Gin
- **Database**: PostgreSQL 16
- **Cache**: Redis 7
- **Job Queue**: Asynq (Redis-backed)
- **Logging**: Zap
- **Configuration**: Viper
- **Authentication**: JWT

## Prerequisites

- Go 1.22 or higher
- Docker and Docker Compose (for local development)
- PostgreSQL 16 (if running without Docker)
- Redis 7 (if running without Docker)
- Make (optional, for convenience commands)

## Getting Started

### 1. Clone the Repository

```bash
git clone https://github.com/joydeep-QM/Caring-touch.git
cd Caring-touch
```

### 2. Set Up Environment Variables

```bash
cp .env.example .env
# Edit .env with your configuration
```

### 3. Start Dependencies with Docker

```bash
make docker-up
```

This will start:
- PostgreSQL (port 5432)
- Redis (port 6379)
- MinIO (ports 9000, 9001)
- Adminer (port 8081) - Database UI

### 4. Run Database Migrations

```bash
# Install golang-migrate first
go install -tags 'postgres' github.com/golang-migrate/migrate/v4/cmd/migrate@latest

# Run migrations
export DATABASE_URL="postgres://caringtouch:caringtouch@localhost:5432/caringtouch?sslmode=disable"
make migrate-up
```

### 5. Run the Application

#### Option A: Run Directly with Go

```bash
# Terminal 1: API Server
make run-api

# Terminal 2: Background Worker
make run-worker
```

#### Option B: Build and Run Binaries

```bash
# Build
make build

# Run
./bin/api      # API server
./bin/worker   # Background worker
```

#### Option C: Run with Docker Compose (Full Stack)

```bash
make docker-build
make docker-up
```

### 6. Verify Installation

Check health endpoints:

```bash
# Health check
curl http://localhost:8080/health

# Readiness check (checks dependencies)
curl http://localhost:8080/ready
```

## API Documentation

### Authentication Endpoints

```bash
# Register a new user
POST /api/v1/auth/register
{
  "email": "doctor@example.com",
  "phone": "+919876543210",
  "password": "securepassword",
  "role": "doctor"
}

# Login
POST /api/v1/auth/login
{
  "email": "doctor@example.com",
  "password": "securepassword"
}

# Get profile (requires authentication)
GET /api/v1/auth/profile
Headers: Authorization: Bearer <token>

# Logout
POST /api/v1/auth/logout
{
  "refresh_token": "<refresh_token>"
}
```

### Appointment Endpoints (Coming Soon)

```bash
# Create appointment
POST /api/v1/appointments

# Get appointment
GET /api/v1/appointments/:id

# Update appointment
PUT /api/v1/appointments/:id

# Cancel appointment
DELETE /api/v1/appointments/:id

# Check availability
GET /api/v1/appointments/availability
```

## Development

### Running Tests

```bash
# Run all tests
make test

# Run with coverage
make test-coverage
```

### Code Formatting

```bash
# Format code
make fmt

# Run linter
make lint
```

### Database Operations

```bash
# Reset database (down + up migrations)
make db-reset

# Create a new migration
make migrate-create name=add_prescriptions_table
```

### Docker Commands

```bash
# Start services
make docker-up

# Stop services
make docker-down

# View logs
make docker-logs

# Rebuild images
make docker-build
```

## Module Development Guide

### Creating a New Module

1. Create module directory: `internal/modules/mymodule/`
2. Add required files:
   - `models.go` - Domain models and DTOs
   - `repository.go` - Data access layer
   - `service.go` - Business logic
   - `handler.go` - HTTP handlers
   - `module.go` - Module initialization and routing

3. Register module in `cmd/api/main.go`

### Event-Driven Communication

Modules communicate via an in-process event bus:

```go
// Publish an event
eventBus.Publish(events.AppointmentCreated{
    AppointmentID: "123",
    PatientID:     "456",
    DoctorID:      "789",
    Timestamp:     time.Now(),
})

// Subscribe to an event
eventBus.Subscribe(events.AppointmentCreated{}, func(e events.Event) {
    evt := e.(events.AppointmentCreated)
    // Handle event
})
```

## Deployment

### Production Deployment

1. **Build Docker Image**:
   ```bash
   docker build -f docker/Dockerfile -t caring-touch:latest .
   ```

2. **Run with Docker Compose**:
   ```bash
   docker-compose -f docker/docker-compose.yml up -d
   ```

3. **Environment Variables**: Ensure all production environment variables are set

### Deployment Options

- **Single VPS**: Deploy with Docker Compose on Hetzner/DigitalOcean ($50/month)
- **Platform-as-a-Service**: Deploy to Railway.app or Render.com (zero-DevOps)
- **Kubernetes**: Use provided manifests (for future scaling)

## Monitoring

### Health Checks

- `GET /health` - Basic health check
- `GET /ready` - Readiness probe (checks database, cache)

### Metrics (TODO)

- Prometheus metrics at `/metrics`
- Grafana dashboards for visualization

### Logging

Structured logging with Zap:
- JSON format in production
- Pretty format in development
- Request ID tracking
- Error tracking with stack traces

## Roadmap

### Phase 1: MVP (Current)
- [x] Project scaffolding
- [x] Authentication module (complete)
- [ ] Scheduling module
- [ ] Clinical module (EHR, prescriptions)
- [ ] Patient dashboard
- [ ] Payment integration
- [ ] Notification system

### Phase 2: ABDM Integration
- [ ] ABHA number linking
- [ ] Health record sharing
- [ ] Consent management

### Phase 3: Advanced Features
- [ ] Laboratory integration
- [ ] Pharmacy integration
- [ ] Emergency coordination
- [ ] Telemedicine
- [ ] Health coach

### Phase 4: Scale
- [ ] Extract modules to microservices
- [ ] Add message queue (RabbitMQ/Kafka)
- [ ] Implement API gateway
- [ ] Multi-region deployment

## Contributing

1. Fork the repository
2. Create a feature branch (`git checkout -b feature/amazing-feature`)
3. Commit your changes (`git commit -m 'Add amazing feature'`)
4. Push to the branch (`git push origin feature/amazing-feature`)
5. Open a Pull Request

## License

This project is licensed under the MIT License - see the LICENSE file for details.

## Support

For issues and questions:
- Create an issue on GitHub
- Email: support@caringtouch.health

## Team

Built by 2 Go developers for the Indian healthcare ecosystem.
