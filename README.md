# Go Circuit Breaker Example

This project demonstrates how to implement and configure a **Circuit Breaker pattern** in Go using the [`sony/gobreaker`](https://github.com/sony/gobreaker) library.  
It also includes a mock API server that randomly fails, simulating real-world instability between microservices.

---

## Overview

In distributed systems, failures are inevitable, external APIs might go down, latency can increase, or network partitions can occur.  
The **Circuit Breaker** pattern prevents your service from continuously trying to reach a failing dependency, helping to:

- Reduce cascading failures  
- Improve response times  
- Allow recovery when the external service becomes healthy again  

---

## How It Works

The circuit breaker behaves much like an electrical switch:

| State | Description |
|--------|--------------|
| **Closed** | All requests are allowed. Failures are counted. |
| **Open** | Requests are immediately rejected. The system waits for a timeout before trying again. |
| **Half-Open** | A limited number of requests are allowed to test if the service has recovered. |

---

## Project Structure

```
go-circuit-breaker/
├── cmd/
│   └── main.go           # Main service with circuit breaker logic
├── internal/
│   ├── mockserver.go     # Mock unstable API (simulates random failures)
└── go.mod
```

---

## Running the Project

### 1️⃣ Start the mock server
This will simulate an unstable API that fails randomly:

```bash
go run internal/mockserver.go
```

You should see:
```
Mock server running on :8081
```

---

### 2️⃣ Run the main service
In another terminal, start the client that uses the circuit breaker:

```bash
go run cmd/main.go
```

You’ll see output like:
```
Success: OK
Error: failed request
Error: failed request
Error: failed request
State changed: closed -> open
Error: circuit breaker is open
Error: circuit breaker is open
State changed: open -> half-open
State changed: half-open -> closed
```

---

## Circuit Breaker Configuration

The main configuration is defined as follows:

```go
settings := gobreaker.Settings{
    Name:        "HTTP GET Circuit Breaker",
    MaxRequests: 1,
    Interval:    0,
    Timeout:     5 * time.Second,
    ReadyToTrip: func(counts gobreaker.Counts) bool {
        return counts.ConsecutiveFailures >= 3
    },
    OnStateChange: func(name string, from gobreaker.State, to gobreaker.State) {
        fmt.Printf("State changed: %v -> %v\n", from, to)
    },
}
```

---

### Explanation of Each Setting

| Setting | Description | Example Value |
|----------|--------------|----------------|
| **Name** | Identifier for the circuit breaker (useful for logs/metrics). | `"HTTP GET Circuit Breaker"` |
| **MaxRequests** | Number of requests allowed during the **half-open** state. If these succeed, the circuit closes again. | `1` |
| **Interval** | Time window after which internal counts (success/failure) are reset. `0` means no reset until the circuit closes. | `0` |
| **Timeout** | Duration the circuit remains **open** before transitioning to **half-open**. | `5 * time.Second` |
| **ReadyToTrip** | Function that determines when to open the circuit. In this case, it opens after 3 consecutive failures. | `counts.ConsecutiveFailures >= 3` |
| **OnStateChange** | Callback executed when the circuit’s state changes (useful for logging and observability). | Prints state transition |

---

## State Transition Flow

```
           ┌──────────────────────────┐
           │    CLOSED (Healthy)      │
           │  • All requests allowed  │
           │  • Track failures        │
           └───────────┬──────────────┘
                       │ 3 failures
                       ▼
           ┌──────────────────────────┐
           │     OPEN (Failing)       │
           │  • Reject all requests   │
           │  • Wait 5 seconds        │
           └───────────┬──────────────┘
                       │ timeout
                       ▼
           ┌──────────────────────────┐
           │ HALF-OPEN (Testing)      │
           │  • Allow 1 request       │
           └───────────┬──────────────┘
                 ┌─────┴─────┐
          success│           │failure
                 ▼           ▼
          CLOSED again     OPEN again
```

---

## Example Log Output

```
Success: OK
Error: failed request
Error: failed request
Error: failed request
State changed: closed -> open
Error: circuit breaker is open
Error: circuit breaker is open
State changed: open -> half-open
State changed: half-open -> closed
```

---

## Technologies Used

- **Go** `>=1.21`
- **github.com/sony/gobreaker** for circuit breaker logic

---

## Educational Notes

This project is intentionally simple and educational — it focuses on demonstrating how the **Circuit Breaker pattern** works under failure conditions.  
In production systems, you would typically combine this with:
- **Retries with backoff**
- **Fallback responses or caches**
- **Observability tools (Grafana, Prometheus, etc.)**

---
