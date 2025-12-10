# Centralized Logging System

A high-performance log collection microservice written in Go. It receives logs over TCP/UDP using the gnet framework, processes them through a worker pool, and forwards them to a central logging service.

## Features

- **High-Performance Networking**: Uses [gnet](https://github.com/panjf2000/gnet) for event-driven, non-blocking I/O
- **Length-Prefixed Protocol**: Messages are framed with a 4-byte big-endian length prefix followed by JSON payload
- **Worker Pool Architecture**: Configurable number of workers with a shared channel for load balancing
- **Batch Forwarding**: Logs are batched before forwarding to reduce HTTP overhead
- **Timeout-Based Flushing**: Partial batches are flushed after a configurable timeout
- **Blacklist Filtering**: Filter logs by username or source IP
- **Graceful Shutdown**: Proper cleanup on SIGINT/SIGTERM signals
- **Configurable Timeouts**: Submit timeout prevents blocking when the system is overloaded

## Architecture

```
┌─────────────────┐     ┌─────────────────┐     ┌─────────────────┐
│   TCP/UDP       │     │   Worker Pool   │     │  Batch          │
│   gnet Server   │────▶│   (Shared       │────▶│  Forwarder      │────▶ Central Logging
│                 │     │    Channel)     │     │                 │      Service
└─────────────────┘     └─────────────────┘     └─────────────────┘
                              │
                              ▼
                        ┌─────────────────┐
                        │   Parser        │
                        │   Enricher      │
                        └─────────────────┘
```

## Message Format

### Wire Protocol

```
[4 bytes: message length (big-endian)] [N bytes: JSON payload]
```

### Expected JSON Structure

```json
{
  "timestamp": "2025-07-29T12:35:24Z",
  "event.category": "login.audit",
  "event.source.type": "sshd",
  "username": "john",
  "hostname": "server01",
  "severity": "INFO",
  "source.ip": "192.168.1.100",
  "message": "User logged in successfully"
}
```

## Configuration

Create a `config.json` file:

```json
{
  "worker_count": 4,
  "channel_buffer_size": 1000,
  "bind_address": "0.0.0.0",
  "tcp_port": 5514,
  "udp_port": 5515,
  "central_logging_url": "http://localhost:8085",
  "forward_timeout_ms": 5000,
  "submit_timeout_ms": 100,
  "batch_size": 100,
  "batch_flush_timeout_ms": 5000,
  "blacklisted_usernames": ["admin", "root", "test"],
  "blacklisted_ips": ["192.168.1.100", "10.0.0.50"]
}
```

### Configuration Options

| Option | Default | Description |
|--------|---------|-------------|
| `worker_count` | 4 | Number of worker goroutines |
| `channel_buffer_size` | 1000 | Size of the shared log channel buffer |
| `bind_address` | 0.0.0.0 | IP address to bind the server to |
| `tcp_port` | 5514 | TCP port to listen on (0 to disable) |
| `udp_port` | 5515 | UDP port to listen on (0 to disable) |
| `central_logging_url` | http://localhost:8085 | URL of the central logging service |
| `forward_timeout_ms` | 5000 | HTTP request timeout in milliseconds |
| `submit_timeout_ms` | 100 | Max time to wait when submitting to channel |
| `batch_size` | 100 | Number of logs to batch before forwarding |
| `batch_flush_timeout_ms` | 5000 | Max time before flushing partial batch |
| `blacklisted_usernames` | [] | Usernames to flag as blacklisted |
| `blacklisted_ips` | [] | IP addresses to flag as blacklisted |

## Building

### Local Build

```bash
go build -o log-collector .
```

### Run

```bash
./log-collector -config config.json
```

## Docker

### Build Docker Image

```bash
docker build -t log-collector:latest .
```

### Run with Docker

```bash
docker run -d \
  --name log-collector \
  -p 5514:5514 \
  -p 5515:5515/udp \
  -v $(pwd)/config.json:/app/config.json:ro \
  log-collector:latest
```

### Docker Compose

```yaml
version: '3.8'
services:
  log-collector:
    build: .
    ports:
      - "5514:5514"
      - "5515:5515/udp"
    volumes:
      - ./config.json:/app/config.json:ro
    environment:
      - CONFIG_PATH=/app/config.json
    restart: unless-stopped
```

## Testing

Run all tests with coverage:

```bash
go test ./... -cover
```

Run tests with verbose output:

```bash
go test ./... -v
```

Generate coverage report:

```bash
go test ./... -coverprofile=coverage.out
go tool cover -html=coverage.out -o coverage.html
```

## Project Structure

```
.
├── config/           # Configuration loading and validation
├── enricher/         # Log enrichment (blacklist checking)
├── forwarder/        # HTTP and batch forwarding
├── models/           # Data structures (LogEntry, RawLog)
├── parser/           # JSON log parsing
├── router/           # gnet TCP/UDP server
├── worker/           # Individual worker implementation
├── workerpool/       # Worker pool management
├── main.go           # Application entry point
├── config.json       # Configuration file
├── Dockerfile        # Docker build file
└── README.md         # This file
```

## Sending Test Logs

Example Python script to send a test log:

```python
import socket
import struct
import json

def send_log(host, port, log_data):
    json_bytes = json.dumps(log_data).encode('utf-8')
    length_prefix = struct.pack('>I', len(json_bytes))
    
    with socket.socket(socket.AF_INET, socket.SOCK_STREAM) as sock:
        sock.connect((host, port))
        sock.sendall(length_prefix + json_bytes)

log = {
    "timestamp": "2025-12-10T10:30:00Z",
    "event.category": "login.audit",
    "event.source.type": "sshd",
    "username": "john",
    "hostname": "server01",
    "severity": "INFO",
    "source.ip": "192.168.1.50",
    "message": "User logged in successfully"
}

send_log("localhost", 5514, log)
```

## License

MIT License

