# Docker Deployment Guide

This guide explains how to build and deploy the Linux and Windows log clients using Docker.

## Table of Contents

- [Prerequisites](#prerequisites)
- [Quick Start](#quick-start)
- [Building Docker Images](#building-docker-images)
- [Running with Docker Compose](#running-with-docker-compose)
- [Running Individual Containers](#running-individual-containers)
- [Configuration](#configuration)
- [Monitoring and Logs](#monitoring-and-logs)
- [Troubleshooting](#troubleshooting)

## Prerequisites

- Docker Engine 20.10 or later
- Docker Compose 1.29 or later (for docker-compose.yml)
- At least 512MB of available RAM
- Network access to your log collector server

## Quick Start

### Using Docker Compose (Recommended)

1. **Start both clients:**
   ```bash
   docker-compose up -d
   ```

2. **View logs:**
   ```bash
   docker-compose logs -f
   ```

3. **Stop both clients:**
   ```bash
   docker-compose down
   ```

## Building Docker Images

### Build Linux Log Client

```bash
docker build -f Dockerfile.linux -t linux-log-client:latest .
```

### Build Windows Log Client

```bash
docker build -f Dockerfile.windows -t windows-log-client:latest .
```

### Build Both Images

```bash
docker build -f Dockerfile.linux -t linux-log-client:latest .
docker build -f Dockerfile.windows -t windows-log-client:latest .
```

Or use docker-compose:

```bash
docker-compose build
```

## Running with Docker Compose

### Start Services

```bash
# Start in detached mode
docker-compose up -d

# Start with logs visible
docker-compose up

# Start specific service
docker-compose up -d linux-log-client
```

### Stop Services

```bash
# Stop all services
docker-compose down

# Stop and remove volumes
docker-compose down -v

# Stop specific service
docker-compose stop linux-log-client
```

### Restart Services

```bash
# Restart all services
docker-compose restart

# Restart specific service
docker-compose restart windows-log-client
```

### Scale Services (if needed)

```bash
# Run multiple instances of Linux client
docker-compose up -d --scale linux-log-client=3
```

## Running Individual Containers

### Linux Log Client

```bash
docker run -d \
  --name linux-log-client \
  --hostname linux-client-docker \
  --restart unless-stopped \
  -v $(pwd)/configs/linux-client-config.yaml:/app/config.yaml:ro \
  linux-log-client:latest
```

### Windows Log Client

```bash
docker run -d \
  --name windows-log-client \
  --hostname windows-client-docker \
  --restart unless-stopped \
  -v $(pwd)/configs/windows-client-config.yaml:/app/config.yaml:ro \
  windows-log-client:latest
```

### With Custom Configuration

```bash
docker run -d \
  --name linux-log-client \
  --hostname my-custom-hostname \
  -v /path/to/custom-config.yaml:/app/config.yaml:ro \
  linux-log-client:latest
```

## Configuration

### Using Volume Mounts

Mount your custom configuration file:

```bash
docker run -d \
  -v $(pwd)/configs/linux-client-config.yaml:/app/config.yaml:ro \
  linux-log-client:latest
```

### Modifying Configuration

1. **Edit the configuration file:**
   ```bash
   vim configs/linux-client-config.yaml
   ```

2. **Update the TCP address and port:**
   ```yaml
   hostname: "my-linux-server"
   type: "linux"
   tcp_address: "log-collector.example.com"
   port: 5140
   ```

3. **Restart the container:**
   ```bash
   docker-compose restart linux-log-client
   ```

### Environment Variables

You can set environment variables in docker-compose.yml:

```yaml
environment:
  - TZ=America/New_York
  - CONFIG_PATH=/app/config.yaml
```

## Monitoring and Logs

### View Container Logs

```bash
# View logs for all services
docker-compose logs

# Follow logs in real-time
docker-compose logs -f

# View logs for specific service
docker-compose logs -f linux-log-client

# View last 100 lines
docker-compose logs --tail=100 windows-log-client
```

### Check Container Status

```bash
# List running containers
docker-compose ps

# View detailed container info
docker inspect linux-log-client

# Check resource usage
docker stats
```

### Health Checks

Both containers include health checks. View health status:

```bash
docker inspect --format='{{.State.Health.Status}}' linux-log-client
```

## Networking

### Default Network

The docker-compose.yml creates a bridge network `log-network` with subnet `172.20.0.0/16`.

### Connecting to External Log Collector

Ensure your configuration files point to the correct log collector address:

```yaml
tcp_address: "192.168.1.100"  # Your log collector IP
port: 5140
```

### Using Host Network (if needed)

```bash
docker run -d \
  --name linux-log-client \
  --network host \
  -v $(pwd)/configs/linux-client-config.yaml:/app/config.yaml:ro \
  linux-log-client:latest
```

## Resource Limits

### Default Limits (in docker-compose.yml)

- CPU: 0.5 cores max, 0.1 cores reserved
- Memory: 128MB max, 64MB reserved

### Custom Resource Limits

```bash
docker run -d \
  --name linux-log-client \
  --cpus="0.5" \
  --memory="128m" \
  -v $(pwd)/configs/linux-client-config.yaml:/app/config.yaml:ro \
  linux-log-client:latest
```

## Troubleshooting

### Container Won't Start

1. **Check logs:**
   ```bash
   docker-compose logs linux-log-client
   ```

2. **Verify configuration:**
   ```bash
   docker run --rm -v $(pwd)/configs/linux-client-config.yaml:/app/config.yaml:ro \
     linux-log-client:latest /app/linux-log-client -config /app/config.yaml -h
   ```

3. **Check if port is accessible:**
   ```bash
   docker exec -it linux-log-client nc -zv <tcp_address> <port>
   ```

### Connection Issues

1. **Test network connectivity:**
   ```bash
   docker exec -it linux-log-client ping <log_collector_ip>
   ```

2. **Check if log collector is listening:**
   ```bash
   nc -zv <log_collector_ip> <port>
   ```

3. **Verify DNS resolution:**
   ```bash
   docker exec -it linux-log-client nslookup <log_collector_hostname>
   ```

### High Resource Usage

1. **Check resource usage:**
   ```bash
   docker stats linux-log-client windows-log-client
   ```

2. **Adjust resource limits in docker-compose.yml**

3. **Restart containers:**
   ```bash
   docker-compose restart
   ```

### Rebuild After Code Changes

```bash
# Rebuild and restart
docker-compose up -d --build

# Force rebuild without cache
docker-compose build --no-cache
docker-compose up -d
```

## Production Deployment

### Best Practices

1. **Use specific image tags:**
   ```bash
   docker tag linux-log-client:latest linux-log-client:v1.0.0
   ```

2. **Enable automatic restarts:**
   ```yaml
   restart: unless-stopped
   ```

3. **Set up log rotation:**
   ```yaml
   logging:
     driver: "json-file"
     options:
       max-size: "10m"
       max-file: "3"
   ```

4. **Use secrets for sensitive data:**
   ```yaml
   secrets:
     - log_collector_credentials
   ```

5. **Monitor container health:**
   ```bash
   docker inspect --format='{{.State.Health}}' linux-log-client
   ```

### Docker Swarm Deployment

```bash
# Initialize swarm
docker swarm init

# Deploy stack
docker stack deploy -c docker-compose.yml log-clients

# List services
docker service ls

# Scale service
docker service scale log-clients_linux-log-client=3
```

### Kubernetes Deployment

For Kubernetes deployment, convert docker-compose.yml:

```bash
# Install kompose
curl -L https://github.com/kubernetes/kompose/releases/download/v1.28.0/kompose-linux-amd64 -o kompose
chmod +x kompose
sudo mv kompose /usr/local/bin/

# Convert to Kubernetes manifests
kompose convert -f docker-compose.yml
```

## Cleanup

### Remove Containers

```bash
# Stop and remove containers
docker-compose down

# Remove containers and volumes
docker-compose down -v

# Remove containers, volumes, and images
docker-compose down -v --rmi all
```

### Remove Images

```bash
docker rmi linux-log-client:latest
docker rmi windows-log-client:latest
```

### Prune Unused Resources

```bash
# Remove unused containers, networks, images
docker system prune

# Remove everything including volumes
docker system prune -a --volumes
```

## Support

For issues or questions:
- Check the main README.md
- Review container logs: `docker-compose logs`
- Verify configuration files
- Test network connectivity to log collector

