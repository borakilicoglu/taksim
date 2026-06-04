# AGENTS.md

## Project Overview

Taksim is a cloud-native ride dispatch platform built as a hands-on learning environment for:

- Microservices
- Kubernetes
- GitOps
- Distributed Systems
- Event-Driven Architecture
- Observability
- Production Operations

The goal is not to build a commercial ride-hailing application.

The goal is to simulate real-world backend, platform engineering, and DevOps workflows.

---

# Architecture Principles

## 1. Service Ownership

Each service owns:

- Its domain
- Its business logic
- Its API contracts
- Its persistence layer

Services must not directly access another service's database.

Communication must occur through:

- REST
- gRPC
- Events

---

## 2. Database Independence

Never share tables across services.

Bad:

```text
Auth Service
Ride Service

→ same users table
```

Good:

```text
Auth Service DB

Ride Service DB

Location Service DB
```

Data synchronization should happen through APIs or events.

---

## 3. API First

Every service must expose:

```text
/health
/version
/metrics
```

All APIs must be documented.

OpenAPI is preferred.

---

## 4. Observability First

Every service must support:

- Structured logging
- Metrics
- Tracing

Mandatory:

- OpenTelemetry
- Prometheus metrics

Every request should be traceable across services.

---

## 5. Container First

Every service must be deployable independently.

Required:

- Dockerfile
- Health checks
- Environment configuration

A service must never depend on local machine state.

---

## Service List

### api-gateway

Responsibilities:

- Public entry point
- Routing
- Authentication forwarding
- Rate limiting
- Request aggregation

Does NOT contain business logic.

---

### auth-service

Responsibilities:

- Registration
- Login
- JWT issuance
- Identity management

Owns:

```text
users
sessions
```

---

### ride-service

Responsibilities:

- Ride creation
- Ride lifecycle
- Ride state transitions

Owns:

```text
rides
ride_events
```

---

### location-service

Responsibilities:

- Driver locations
- Nearby searches
- Geospatial operations

Owns:

```text
driver_locations
```

PostGIS is preferred.

---

### matching-service

Responsibilities:

- Driver assignment
- Dispatch algorithms
- Candidate ranking

Consumes:

- Ride requests
- Driver locations

---

### payment-service

Responsibilities:

- Fare calculation
- Transactions
- Payment processing

Owns:

```text
payments
transactions
```

Mock payment providers initially.

---

### notification-service

Responsibilities:

- Push notifications
- SMS simulation
- Email simulation

Consumes events from other services.

---

# Event Driven Design

RabbitMQ is the primary event transport.

Examples:

```text
ride.requested
ride.accepted
ride.started
ride.completed

payment.completed

driver.online
driver.offline
```

Services should react to events when possible.

Prefer events over synchronous calls.

---

# Repository Structure

```text
services/
├── api-gateway
├── auth-service
├── ride-service
├── location-service
├── matching-service
├── payment-service
└── notification-service

infra/
├── postgres
├── redis
├── rabbitmq

observability/
├── opentelemetry
├── prometheus
└── grafana

helm/

simulator/
```

---

# Coding Standards

## General

- Services are written in Go.
- Keep services small.
- Avoid premature abstractions.
- Prefer readability over cleverness.
- Prefer explicit code over magic.

---

## Error Handling

Never swallow errors.

Bad:

```go
_ = repository.Save()
```

Good:

```go
if err := repository.Save(); err != nil {
    return err
}
```

---

## Logging

Use structured logs.

Bad:

```text
Ride failed
```

Good:

```json
{
  "ride_id": "123",
  "driver_id": "456",
  "status": "failed"
}
```

---

## Configuration

Configuration must come from:

```text
Environment Variables
ConfigMaps
Secrets
```

Never hardcode credentials.

---

# Kubernetes Rules

Every service must provide:

- Deployment
- Service
- ConfigMap
- Secret
- HorizontalPodAutoscaler

Optional:

- Ingress

---

# Health Endpoints

Required:

```http
GET /health
```

Returns:

```json
{
  "status": "ok"
}
```

---

# Metrics

Required:

```text
request_count
request_duration
error_count
```

Custom metrics encouraged.

Examples:

```text
rides_created_total
active_drivers
matching_duration_seconds
```

---

# Distributed Tracing

All incoming requests must create or continue a trace.

Trace flow example:

```text
Gateway
→ Ride Service
→ Matching Service
→ Location Service
→ Payment Service
```

The complete request path should be visible in Grafana.

---

# Traffic Simulator

The simulator exists to generate realistic load.

Driver Bot:

- Login
- Go online
- Send location updates
- Accept rides

Passenger Bot:

- Request rides
- Cancel rides
- Complete rides

Simulation targets:

```text
100 Drivers
500 Drivers
1000 Drivers
```

---

# Failure Injection

The platform should support:

- Pod failures
- Service failures
- Network latency
- Queue congestion
- Database slowdowns

The purpose is to observe recovery behavior.

---

# GitOps

All deployments originate from Git.

Required flow:

```text
GitHub
→ GitHub Actions
→ Container Registry
→ Helm
→ ArgoCD
→ Kubernetes
```

Manual production changes should be avoided.

---

# Learning Objectives

By working on Taksim, contributors should gain experience with:

- Docker
- Kubernetes
- Helm
- RabbitMQ
- OpenTelemetry
- Prometheus
- Grafana
- ArgoCD
- GitOps
- Distributed Systems
- Production Operations
- Microservices
- Service Communication
- Cloud Native Architecture
