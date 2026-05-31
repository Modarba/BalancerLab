# BalancerLab

A practical and educational Go project that demonstrates important distributed systems concepts such as load balancing, health checking, sticky sessions, caching, and asynchronous message queues.

The project runs as an HTTP API on `localhost:8080` and can be tested using Postman, a web browser, or PowerShell.

## Features

* Multiple Load Balancing Algorithms:

  * Round Robin
  * Least Connections
  * Power of Two Choices (P2C)
  * Weighted Round Robin
  * Consistent Hashing
  * Adaptive Load Balancing
  * Join Idle Queue (JIQ)
* Health Checker for monitoring server availability.
* Cache Store with Cache Stampede protection.
* Sticky Sessions using Cookies.
* Asynchronous Message Queue using Go channels.
* Distributed Systems Demonstrations:

  * Latency
  * Partial Failure
  * Concurrency
* Unit Tests for core packages.

## Project Structure

```text
.
├── go.mod
├── main.go
└── internal
    ├── api
    │   └── server.go
    ├── cache
    │   ├── store.go
    │   └── store_test.go
    ├── demo
    │   └── four_horsemen.go
    ├── health
    │   ├── checker.go
    │   └── checker_test.go
    ├── lb
    │   ├── adaptive.go
    │   ├── consistent_hash.go
    │   ├── jiq.go
    │   ├── least_connections.go
    │   ├── p2c.go
    │   ├── round_robin.go
    │   ├── server.go
    │   ├── weighted_round_robin.go
    │   └── lb_test.go
    ├── messaging
    │   ├── queue.go
    │   └── queue_test.go
    └── session
        ├── manager.go
        └── manager_test.go
```

## Requirements

* Go installed on your machine.
* Postman (optional) for API testing.

To verify your Go installation:

```powershell
go version
```

## Running the Project

Open a terminal inside the project directory:

```powershell
cd C:\Users\ASUS\Desktop\Go-App
go run .
```

If the application starts successfully, you should see:

```text
API server is running on http://localhost:8080
```

The API is now ready for testing.

## Testing with Postman

### Health Check

```http
GET http://localhost:8080/health
```

Expected response:

```json
{
  "status": "ok"
}
```

### List Servers

```http
GET http://localhost:8080/servers
```

Returns the available servers along with their health status, connection count, and metrics.

### Load Balancing

```http
GET http://localhost:8080/lb/select?strategy=round_robin
GET http://localhost:8080/lb/select?strategy=least_connections
GET http://localhost:8080/lb/select?strategy=p2c
GET http://localhost:8080/lb/select?strategy=weighted_round_robin
GET http://localhost:8080/lb/select?strategy=adaptive
GET http://localhost:8080/lb/select?strategy=consistent_hash&user_id=user-42
```

Each request returns the server selected by the chosen algorithm.

### Update Server Health

```http
POST http://localhost:8080/servers/health?name=server-3&healthy=true
POST http://localhost:8080/servers/health?name=server-2&healthy=false
```

This allows you to test how load-balancing algorithms skip unhealthy servers.

### Update Server Metrics

```http
POST http://localhost:8080/servers/metrics?name=server-2&cpu=97&memory=70&errors=20
```

If `cpu > 95` or `errors > 15`, the server is automatically marked as unhealthy.

### Join Idle Queue (JIQ)

Register an idle server:

```http
POST http://localhost:8080/jiq/register?name=server-1
```

Select the first available idle server:

```http
GET http://localhost:8080/jiq/select
```

### Cache

Retrieve a cached value:

```http
GET http://localhost:8080/cache?key=config
```

Repeat the request and you will receive the same cached value.

Delete the cache entry:

```http
DELETE http://localhost:8080/cache?key=config
```

Request the value again and a new value will be generated.

### Message Queue

Send a message:

```http
POST http://localhost:8080/queue
```

Request body:

```json
{
  "body": "order-created"
}
```

View processed messages:

```http
GET http://localhost:8080/queue
```

View pending message count:

```http
GET http://localhost:8080/queue/pending
```

### Sticky Sessions

Create a sticky session associated with a server:

```http
GET http://localhost:8080/session/set?server=server-1
```

Retrieve the server associated with the current session:

```http
GET http://localhost:8080/session/get
```

Note: Postman usually stores cookies automatically. If the second request does not work, ensure that Cookie Jar is enabled.

## Running Tests

Run all tests:

```powershell
go test ./...
```

Expected successful output:

```text
ok  	go-app/internal/cache
ok  	go-app/internal/health
ok  	go-app/internal/lb
ok  	go-app/internal/messaging
ok  	go-app/internal/session
```

Run additional static analysis:

```powershell
go vet ./...
```

If no output is displayed, no issues were detected.

## Race Detector Notes

You can run:

```powershell
go test -race ./...
```

On Windows, this requires CGO to be enabled and a compiler such as `gcc` to be available in your system `PATH`. Without `gcc`, the command may fail even if the code and standard tests pass successfully.

## Quick PowerShell Examples

After starting the server:

```powershell
Invoke-RestMethod http://localhost:8080/health
Invoke-RestMethod http://localhost:8080/servers
Invoke-RestMethod "http://localhost:8080/lb/select?strategy=round_robin"
Invoke-RestMethod "http://localhost:8080/cache?key=config"
```

## Overview

BalancerLab is more than a simple API. It serves as a mini laboratory for exploring distributed systems behavior:

* What happens when a server fails?
* How is the best server selected?
* How can a user consistently stay connected to the same server?
* How can cache stampedes be prevented?
* How can background tasks be processed without blocking requests?

These concepts form the foundation of building scalable, resilient, and production-ready backend systems.
