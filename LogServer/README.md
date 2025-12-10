# Log Server Microservice

A high-performance log ingestion and query microservice built with Go, Gin framework, and MongoDB.

## Features

- **Log Ingestion**: Accept logs via POST `/api/v1/ingest`
- **Log Querying**: Query logs with filters via GET `/api/v1/logs`
- **MongoDB Storage**: Scalable NoSQL storage with indexed queries
- **Modular Architecture**: Clean separation of concerns with interfaces
- **Graceful Shutdown**: Proper cleanup of resources
- **Health Checks**: Monitor service and database health

## Architecture

```
LogServer/
├── cmd/
│   └── server/
│       └── main.go              # Application entry point
├── internal/
│   ├── config/
│   │   └── config.go            # Configuration management
│   ├── handlers/
│   │   └── log_handler.go       # HTTP request handlers
│   ├── models/
│   │   └── log.go               # Domain models
│   └── storage/
│       ├── interface.go         # Storage interface
│       └── mongodb.go           # MongoDB implementation
├── .env.example                 # Environment variables template
├── go.mod                       # Go module definition
└── README.md                    # This file
```

## Prerequisites

- Go 1.21 or higher
- MongoDB 4.4 or higher

## Installation

1. Clone the repository:
```bash
cd /home/aashil-shah/GolandProjects/LogServer
```

2. Install dependencies:
```bash
go mod download
```

3. Set up environment variables:
```bash
cp .env.example .env
# Edit .env with your configuration
```

4. Start MongoDB (if not already running):
```bash
# Using Docker
docker run -d -p 27017:27017 --name mongodb mongo:latest

# Or using local installation
mongod --dbpath /path/to/data
```

## Running the Service

```bash
go run cmd/server/main.go
```

The server will start on `http://0.0.0.0:8080` by default.

## API Endpoints

### 1. Health Check
```bash
GET /health
```

**Response:**
```json
{
  "status": "healthy",
  "storage": "connected"
}
```

### 2. Ingest Log
```bash
POST /api/v1/ingest
Content-Type: application/json
```

**Request Body:**
```json
{
  "service": "windows_logout",
  "level": "info",
  "username": "admin",
  "message": "User logged out successfully",
  "is_blacklisted": false,
  "metadata": {
    "ip": "192.168.1.100",
    "session_id": "abc123"
  }
}
```

**Response:**
```json
{
  "message": "Log ingested successfully",
  "id": "507f1f77bcf86cd799439011"
}
```

### 3. Query Logs
```bash
GET /api/v1/logs
```

**Supported Query Parameters:**

| Parameter | Type | Description | Example |
|-----------|------|-------------|---------|
| `service` | string | Filter by service name | `?service=windows_logout` |
| `level` | string | Filter by log level | `?level=error` |
| `username` | string | Filter by username | `?username=root` |
| `is.blacklisted` | boolean | Filter by blacklist status | `?is.blacklisted=true` |
| `limit` | integer | Limit number of results | `?limit=10` |
| `sort` | string | Sort by field (prefix with `-` for descending) | `?sort=-timestamp` |
| `skip` | integer | Skip number of results (pagination) | `?skip=20` |

**Example Queries:**

```bash
# Get all logs from windows_logout service
GET /api/v1/logs?service=windows_logout

# Get error logs
GET /api/v1/logs?level=error

# Get logs for specific user with limit
GET /api/v1/logs?username=root&limit=10

# Get blacklisted logs sorted by timestamp
GET /api/v1/logs?is.blacklisted=true&sort=-timestamp

# Combined filters
GET /api/v1/logs?service=linux_login&level=warn&limit=5
```

**Response:**
```json
{
  "count": 2,
  "logs": [
    {
      "id": "507f1f77bcf86cd799439011",
      "timestamp": "2024-12-10T14:30:00Z",
      "service": "windows_logout",
      "level": "info",
      "username": "admin",
      "message": "User logged out successfully",
      "is_blacklisted": false,
      "metadata": {
        "ip": "192.168.1.100",
        "session_id": "abc123"
      }
    }
  ]
}
```

## Configuration

Configuration is managed through environment variables. Create a `.env` file or set environment variables:

| Variable | Default | Description |
|----------|---------|-------------|
| `SERVER_PORT` | `8080` | HTTP server port |
| `SERVER_HOST` | `0.0.0.0` | HTTP server host |
| `MONGO_URI` | `mongodb://localhost:27017` | MongoDB connection URI |
| `MONGO_DATABASE` | `logserver` | MongoDB database name |
| `MONGO_COLLECTION` | `logs` | MongoDB collection name |
| `MONGO_TIMEOUT` | `10` | MongoDB operation timeout (seconds) |
| `GIN_MODE` | `release` | Gin mode (debug/release/test) |

## Testing with cURL

### Ingest a log:
```bash
curl -X POST http://localhost:8080/api/v1/ingest \
  -H "Content-Type: application/json" \
  -d '{
    "service": "linux_login",
    "level": "info",
    "username": "root",
    "message": "SSH login successful",
    "is_blacklisted": false
  }'
```

### Query logs:
```bash
# Get all logs
curl http://localhost:8080/api/v1/logs

# Filter by service
curl http://localhost:8080/api/v1/logs?service=linux_login

# Filter with multiple parameters
curl "http://localhost:8080/api/v1/logs?service=linux_login&level=info&limit=5"
```

## Database Indexes

The service automatically creates the following indexes on startup for optimal query performance:

- `timestamp` (descending)
- `service`
- `level`
- `username`
- `is_blacklisted`

## Error Handling

The API returns appropriate HTTP status codes:

- `200 OK`: Successful query
- `201 Created`: Log successfully ingested
- `400 Bad Request`: Invalid request parameters
- `500 Internal Server Error`: Server or database error
- `503 Service Unavailable`: Database connection issue

## Development

### Build the application:
```bash
go build -o logserver cmd/server/main.go
```

### Run with debug mode:
```bash
GIN_MODE=debug go run cmd/server/main.go
```

### Format code:
```bash
go fmt ./...
```

### Run tests (when available):
```bash
go test ./...
```

## Production Deployment

1. Build the binary:
```bash
CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o logserver cmd/server/main.go
```

2. Set production environment variables

3. Run the binary:
```bash
./logserver
```

## License

MIT License

