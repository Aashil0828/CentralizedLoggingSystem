# Quick Start Guide

Get the Log Server up and running in 5 minutes!

## Prerequisites

- Go 1.21+ installed
- Docker and Docker Compose installed (for MongoDB)
- `curl` and `jq` for testing (optional)

## Step 1: Start MongoDB

```bash
make docker-up
```

This will start MongoDB in a Docker container on port 27017.

## Step 2: Run the Server

```bash
make run
```

Or build and run:

```bash
make build
./bin/logserver
```

The server will start on `http://localhost:8085`

## Step 3: Test the API

### Check Health

```bash
curl http://localhost:8085/health
```

### Ingest a Log

```bash
curl -X POST http://localhost:8085/api/v1/ingest \
  -H "Content-Type: application/json" \
  -d '{
    "service": "linux_login",
    "level": "info",
    "username": "root",
    "message": "SSH login successful",
    "is_blacklisted": false
  }'
```

### Query Logs

```bash
# Get all logs
curl http://localhost:8085/api/v1/logs

# Filter by service
curl http://localhost:8085/api/v1/logs?service=linux_login

# Filter by level
curl http://localhost:8085/api/v1/logs?level=error

# Multiple filters
curl "http://localhost:8085/api/v1/logs?service=linux_login&level=info&limit=5"
```

## Step 4: Run Automated Tests

```bash
make test-api
```

This will run a comprehensive test script that:
- Ingests multiple logs
- Tests all query filters
- Validates responses

## Common Commands

```bash
# Start MongoDB
make docker-up

# Stop MongoDB
make docker-down

# View MongoDB logs
make docker-logs

# Build the application
make build

# Run the application
make run

# Format code
make format

# Clean build artifacts
make clean

# Start dev environment (MongoDB + Server)
make dev
```

## Environment Variables

Create a `.env` file to customize configuration:

```bash
cp .env.example .env
```

Edit `.env`:

```env
SERVER_PORT=8085
SERVER_HOST=0.0.0.0
MONGO_URI=mongodb://localhost:27017
MONGO_DATABASE=logserver
MONGO_COLLECTION=logs
```

## Troubleshooting

### MongoDB Connection Error

If you see "failed to connect to MongoDB":

1. Check if MongoDB is running:
   ```bash
   docker ps | grep mongodb
   ```

2. Restart MongoDB:
   ```bash
   make docker-down
   make docker-up
   ```

### Port Already in Use

If port 8085 is already in use, change it in `.env`:

```env
SERVER_PORT=9090
```

### View MongoDB Data

Connect to MongoDB shell:

```bash
docker exec -it logserver-mongodb mongosh
```

Then:

```javascript
use logserver
db.logs.find().pretty()
db.logs.countDocuments()
```

## Next Steps

- Read the full [README.md](README.md) for detailed API documentation
- Explore the codebase structure
- Add custom filters or features
- Integrate with your log clients

## Example Use Cases

### 1. Monitor Failed Logins

```bash
# Ingest failed login
curl -X POST http://localhost:8085/api/v1/ingest \
  -H "Content-Type: application/json" \
  -d '{
    "service": "linux_login",
    "level": "error",
    "username": "hacker",
    "message": "Failed login attempt",
    "is_blacklisted": true
  }'

# Query blacklisted users
curl "http://localhost:8085/api/v1/logs?is.blacklisted=true"
```

### 2. Track User Activity

```bash
# Query all activity for a user
curl "http://localhost:8085/api/v1/logs?username=root&sort=-timestamp&limit=20"
```

### 3. Service-Specific Logs

```bash
# Get all Windows logout events
curl "http://localhost:8085/api/v1/logs?service=windows_logout"

# Get Linux login warnings
curl "http://localhost:8085/api/v1/logs?service=linux_login&level=warn"
```

## Production Deployment

For production deployment:

1. Use a managed MongoDB service (MongoDB Atlas, AWS DocumentDB, etc.)
2. Set `GIN_MODE=release`
3. Configure proper authentication and TLS
4. Use environment variables for sensitive configuration
5. Set up monitoring and logging
6. Use a reverse proxy (nginx, Caddy) for HTTPS

Happy logging! 🚀

