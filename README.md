# Golang HTTP Benchmark Tool

A lightweight HTTP benchmark tool written in Go, supporting JWT authentication.

## Features

- Concurrent HTTP requests with configurable workers
- Automatic JWT login before benchmarking
- Detailed statistics: TPS, response time, success rate
- Configurable via command-line flags

## Usage

### Basic usage (default settings)
```bash
go run main.go
```

### Custom parameters
```bash
go run main.go \
  -base http://localhost:8080 \
  -path /api/orders \
  -c 20 \
  -n 1000 \
  -email alice@example.com \
  -password password123
```

## Flags

| Flag | Default | Description |
|------|---------|-------------|
| -base | http://localhost:8080 | Base URL |
| -path | /api/users | Request path |
| -c | 10 | Concurrent users |
| -n | 100 | Total requests |
| -email | alice@example.com | Login email |
| -password | password123 | Login password |

## Example Output

```
========================================
Target URL:     http://localhost:8080/api/users
Concurrent:     100 users
Total requests: 100000
========================================
Logging in...
Login successful, token acquired.
Running...

Results:
----------------------------------------
Total Requests:   100000
Success:          99984
Failed:           16
Duration:         172.18s
TPS:              580.80
Avg Response:     171ms
Min Response:     6ms
Max Response:     644ms
----------------------------------------
```

## Related Projects

- [spring-microservice-demo](https://github.com/leon-huang-tech/spring-microservice-demo) — The Spring Boot microservice backend used for testing
