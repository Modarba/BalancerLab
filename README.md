# BalancerLab

![Go](https://img.shields.io/badge/Go-1.24-blue)
![Tests](https://img.shields.io/badge/tests-passing-brightgreen)
![License](https://img.shields.io/badge/license-MIT-green)

A practical and educational Go project that demonstrates core distributed systems concepts, including load balancing, health monitoring, sticky sessions, caching, and asynchronous message processing.

BalancerLab provides a hands-on environment for exploring how modern backend systems handle traffic distribution, server failures, state management, and background workloads.

The project runs as an HTTP API on `localhost:8080` and can be tested using Postman, a web browser, or PowerShell.

---

## Features

### Load Balancing Algorithms

* Round Robin
* Least Connections
* Power of Two Choices (P2C)
* Weighted Round Robin
* Consistent Hashing
* Adaptive Load Balancing
* Join Idle Queue (JIQ)

### Additional Components

* Health Checker for monitoring server availability
* Cache Store with Cache Stampede protection
* Sticky Sessions using Cookies
* Asynchronous Message Queue using Go channels
* Distributed Systems Demonstrations:

  * Latency
  * Partial Failure
  * Concurrency
* Unit Tests for core packages

---

## Architecture

BalancerLab is organized into independent packages, each responsible for a specific distributed systems concern:

| Package     | Responsibility                     |
| ----------- | ---------------------------------- |
| `api`       | HTTP API endpoints                 |
| `lb`        | Load balancing algorithms          |
| `health`    | Server health monitoring           |
| `cache`     | In-memory cache implementation     |
| `session`   | Sticky session management          |
| `messaging` | Asynchronous message processing    |
| `demo`      | Distributed systems demonstrations |

---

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

---

## Requirements

* Go 1.24 or later
* Postman (optional)

Verify your Go installation:

```powershell
go version
```

---

## Installation

Clone the repository:

```powershell
git clone <repository-url>
cd BalancerLab
```

Install dependencies:

```powershell
go mod tidy
```

---

## Running the Project

Start the API server:

```powershell
go run .
```

If the application starts successfully, you should see:

```text
API server is running on http://localhost:8080
```

The API is now ready to accept requests.

---

## Load Balancing Strategies

| Strategy             | Description                                                   |
| -------------------- | ------------------------------------------------------------- |
| Round Robin          | Cycles through healthy servers sequentially                   |
| Least Connections    | Selects the server with the fewest active connections         |
| Power of Two Choices | Compares two random servers and picks the better one          |
| Weighted Round Robin | Distributes requests according to server weights              |
| Consistent Hashing   | Routes the same user to the same server whenever possible     |
| Adaptive             | Considers server health and performance metrics               |
| Join Idle Queue      | Assigns requests to servers that advertise themselves as idle |

---

## API Examples

### Health Check

```http
GET http://localhost:8080/health
```

Response:

```json
{
  "status": "ok"
}
```

### List Servers

```http
GET http://localhost:8080/servers
```

Returns all servers with their current state and metrics.

### Load Balancing

```http
GET http://localhost:8080/lb/select?strategy=round_robin

GET http://localhost:8080/lb/select?strategy=least_connections

GET http://localhost:8080/lb/select?strategy=p2c

GET http://localhost:8080/lb/select?strategy=weighted_round_robin

GET http://localhost:8080/lb/select?strategy=adaptive

GET http://localhost:8080/lb/select?strategy=consistent_hash&user_id=user-42
```

### Update Server Health

```http
POST http://localhost:8080/servers/health?name=server-3&healthy=true

POST http://localhost:8080/servers/health?name=server-2&healthy=false
```

### Update Server Metrics

```http
POST http://localhost:8080/servers/metrics?name=server-2&cpu=97&memory=70&errors=20
```

Servers are automatically marked unhealthy when:

* CPU usage exceeds 95%
* Error count exceeds 15

### Join Idle Queue (JIQ)

Register an idle server:

```http
POST http://localhost:8080/jiq/register?name=server-1
```

Select an idle server:

```http
GET http://localhost:8080/jiq/select
```

### Cache

Retrieve a cached value:

```http
GET http://localhost:8080/cache?key=config
```

Delete a cached value:

```http
DELETE http://localhost:8080/cache?key=config
```

### Message Queue

Publish a message:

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

View pending messages:

```http
GET http://localhost:8080/queue/pending
```

### Sticky Sessions

Create a sticky session:

```http
GET http://localhost:8080/session/set?server=server-1
```

Retrieve the assigned server:

```http
GET http://localhost:8080/session/get
```

> Note: Postman usually stores cookies automatically. Ensure Cookie Jar is enabled if session persistence does not work as expected.

---

## Running Tests

Run all tests:

```powershell
go test ./...
```

Run static analysis:

```powershell
go vet ./...
```

Run the race detector:

```powershell
go test -race ./...
```

> On Windows, the race detector requires CGO to be enabled and a compiler such as GCC to be available in the system PATH.

---

## Quick PowerShell Examples

```powershell
Invoke-RestMethod http://localhost:8080/health

Invoke-RestMethod http://localhost:8080/servers

Invoke-RestMethod "http://localhost:8080/lb/select?strategy=round_robin"

Invoke-RestMethod "http://localhost:8080/cache?key=config"
```

---

## Learning Goals

BalancerLab helps demonstrate and experiment with questions such as:

* What happens when a server becomes unavailable?
* How can requests be distributed efficiently?
* How do sticky sessions maintain user affinity?
* How can cache stampedes be prevented?
* How can background processing improve responsiveness?
* How do modern distributed systems balance reliability and performance?

These concepts form the foundation of scalable and resilient backend architectures.

---

## License

Licensed under the MIT License.
