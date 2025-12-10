# Docker Quick Start Guide

Get your log clients running in Docker in under 5 minutes!

## Prerequisites

- Docker installed and running
- Docker Compose installed (optional, but recommended)
- Docker Hub account (recommended to avoid rate limits)

## ⚠️ Important: Docker Authentication

**If you see "too many requests" or rate limit errors**, you need to authenticate with Docker Hub.

### Quick Login

```bash
# Option 1: Use the login script (recommended)
./docker-login.sh

# Option 2: Manual login
docker login
```

**Why?** Docker Hub limits:
- Anonymous users: 100 pulls per 6 hours
- Authenticated users: 200 pulls per 6 hours

📖 **For detailed authentication guide, see [DOCKER_AUTHENTICATION.md](DOCKER_AUTHENTICATION.md)**

## Option 1: Using Docker Compose (Recommended)

### 0. Login to Docker Hub (if not already logged in)

```bash
./docker-login.sh
```

### 1. Build the images

```bash
docker-compose build
```

Or use the build script:

```bash
./docker-build.sh -c
```

Or use the Makefile:

```bash
make docker-build-all
```

### 2. Start the containers

```bash
docker-compose up -d
```

Or:

```bash
make docker-up
```

### 3. View logs

```bash
docker-compose logs -f
```

Or:

```bash
make docker-logs
```

### 4. Stop the containers

```bash
docker-compose down
```

Or:

```bash
make docker-down
```

## Option 2: Using Individual Docker Commands

### 1. Build the images

```bash
# Build Linux client
docker build -f Dockerfile.linux -t linux-log-client:latest .

# Build Windows client
docker build -f Dockerfile.windows -t windows-log-client:latest .
```

Or use the build script:

```bash
# Build both
./docker-build.sh

# Build only Linux
./docker-build.sh -l

# Build only Windows
./docker-build.sh -w
```

### 2. Run the containers

```bash
# Run Linux client
docker run -d \
  --name linux-log-client \
  --hostname linux-client-docker \
  --restart unless-stopped \
  -v $(pwd)/configs/linux-client-config.yaml:/app/config.yaml:ro \
  linux-log-client:latest

# Run Windows client
docker run -d \
  --name windows-log-client \
  --hostname windows-client-docker \
  --restart unless-stopped \
  -v $(pwd)/configs/windows-client-config.yaml:/app/config.yaml:ro \
  windows-log-client:latest
```

### 3. View logs

```bash
# Linux client logs
docker logs -f linux-log-client

# Windows client logs
docker logs -f windows-log-client
```

### 4. Stop the containers

```bash
docker stop linux-log-client windows-log-client
docker rm linux-log-client windows-log-client
```

## Configuration

### Before Running

Edit the configuration files to point to your log collector:

**configs/linux-client-config.yaml:**
```yaml
hostname: "linux-server-01"
type: "linux"
tcp_address: "192.168.1.100"  # Your log collector IP
port: 5140
```

**configs/windows-client-config.yaml:**
```yaml
hostname: "windows-server-01"
type: "windows"
tcp_address: "192.168.1.100"  # Your log collector IP
port: 5141
```

### Using Custom Configuration

```bash
docker run -d \
  --name linux-log-client \
  -v /path/to/your/config.yaml:/app/config.yaml:ro \
  linux-log-client:latest
```

## Useful Commands

### Check Container Status

```bash
# Using docker-compose
docker-compose ps

# Using docker
docker ps | grep log-client
```

### View Real-time Logs

```bash
# All containers
docker-compose logs -f

# Specific container
docker-compose logs -f linux-log-client

# Last 100 lines
docker-compose logs --tail=100 linux-log-client
```

### Restart Containers

```bash
# All containers
docker-compose restart

# Specific container
docker-compose restart windows-log-client
```

### Execute Commands Inside Container

```bash
# Get a shell
docker exec -it linux-log-client sh

# Check network connectivity
docker exec -it linux-log-client ping 192.168.1.100

# View config
docker exec -it linux-log-client cat /app/config.yaml
```

### Check Resource Usage

```bash
docker stats linux-log-client windows-log-client
```

## Troubleshooting

### Network Conflict Error

**Error:** `Pool overlaps with other one on this address space`

**Solution:** The subnet has been updated to `172.28.0.0/16`. If still having issues:

```bash
# Option 1: Clean up old networks
docker network prune

# Option 2: See detailed troubleshooting
# Read DOCKER_NETWORK_TROUBLESHOOTING.md
```

📖 **For detailed network troubleshooting, see [DOCKER_NETWORK_TROUBLESHOOTING.md](DOCKER_NETWORK_TROUBLESHOOTING.md)**

### Container Won't Start

```bash
# Check logs
docker-compose logs linux-log-client

# Check if config is valid
docker run --rm -v $(pwd)/configs/linux-client-config.yaml:/app/config.yaml:ro \
  linux-log-client:latest /app/linux-log-client -config /app/config.yaml -h
```

### Can't Connect to Log Collector

```bash
# Test connectivity from container
docker exec -it linux-log-client ping <log_collector_ip>

# Test port connectivity
docker exec -it linux-log-client nc -zv <log_collector_ip> <port>
```

### Permission Denied (Docker)

```bash
# Add your user to docker group
sudo usermod -aG docker $USER

# Log out and log back in, then try again
```

### Rebuild After Changes

```bash
# Rebuild and restart
docker-compose up -d --build

# Force rebuild without cache
docker-compose build --no-cache
docker-compose up -d
```

## Makefile Commands

If you prefer using make:

```bash
# Build Docker images
make docker-build-all

# Start containers
make docker-up

# View logs
make docker-logs

# Stop containers
make docker-down

# Restart containers
make docker-restart

# Clean up
make docker-clean
```

## Production Tips

1. **Use specific tags instead of 'latest':**
   ```bash
   docker build -f Dockerfile.linux -t linux-log-client:v1.0.0 .
   ```

2. **Set resource limits:**
   ```bash
   docker run -d \
     --cpus="0.5" \
     --memory="128m" \
     linux-log-client:latest
   ```

3. **Enable log rotation:**
   Already configured in docker-compose.yml:
   ```yaml
   logging:
     driver: "json-file"
     options:
       max-size: "10m"
       max-file: "3"
   ```

4. **Use health checks:**
   Already included in Dockerfiles

5. **Run as non-root:**
   Already configured in Dockerfiles

## Next Steps

- Read [DOCKER_DEPLOYMENT.md](DOCKER_DEPLOYMENT.md) for detailed deployment guide
- Configure your log collector to receive logs on ports 5140 and 5141
- Monitor container logs to verify logs are being sent
- Set up monitoring and alerting for production use

## Support

For detailed documentation, see:
- [DOCKER_DEPLOYMENT.md](DOCKER_DEPLOYMENT.md) - Complete deployment guide
- [README.md](README.md) - Main project documentation
- [QUICKSTART.md](QUICKSTART.md) - Binary deployment guide

