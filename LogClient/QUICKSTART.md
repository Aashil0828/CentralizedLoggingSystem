# Quick Start Guide

This guide will help you get both log client microservices up and running quickly.

## Prerequisites

- Go 1.25 or higher installed
- A TCP server listening on the configured ports (or you can test without one to see connection attempts)

## Step 1: Build the Microservices

Run the build script:

```bash
./build.sh
```

Or build manually:

```bash
go build -o bin/linux-log-client ./cmd/linux-log-client
go build -o bin/windows-log-client ./cmd/windows-log-client
```

## Step 2: Configure the Services

The default configurations are already set up in the `configs/` directory:

**Linux Client** (`configs/linux-client-config.yaml`):
- Hostname: `aiops9242`
- TCP Server: `localhost:5140`

**Windows Client** (`configs/windows-client-config.yaml`):
- Hostname: `WIN-EQ5V3RA5F7H`
- TCP Server: `localhost:5141`

### Customizing Configuration

Edit the YAML files to change:
- The hostname that appears in logs
- The TCP server address and port

Example:
```yaml
service:
  hostname: "my-custom-hostname"
  type: "linux"

network:
  tcp_address: "192.168.1.100"
  tcp_port: 8514
```

## Step 3: Run the Services

### Option 1: Run Both Services (Recommended)

Open two terminal windows:

**Terminal 1 - Linux Client:**
```bash
./bin/linux-log-client
```

**Terminal 2 - Windows Client:**
```bash
./bin/windows-log-client
```

### Option 2: Run Individual Services

**Linux Client Only:**
```bash
./bin/linux-log-client
```

**Windows Client Only:**
```bash
./bin/windows-log-client
```

### Option 3: Run with Custom Configuration

```bash
./bin/linux-log-client -config /path/to/custom-config.yaml
./bin/windows-log-client -config /path/to/custom-config.yaml
```

## Step 4: Observe the Logs

Once started, you'll see output like:

**Linux Client:**
```
Loading configuration from: configs/linux-client-config.yaml
=== Linux Log Client Configuration ===
Hostname: aiops9242
TCP Server: localhost:5140
======================================
Connected to TCP server at localhost:5140
Linux Log Client started successfully. Press Ctrl+C to stop.
[Linux Client] Sent: <86> aiops9242 sshd[12345]: Accepted password for motadata from 192.168.1.42 port 54321 ssh2
[Linux Client] Sent: <86> aiops9242 CRON[23456]: (root) CMD (/usr/bin/backup.sh)
...
```

**Windows Client:**
```
Loading configuration from: configs/windows-client-config.yaml
=== Windows Log Client Configuration ===
Hostname: WIN-EQ5V3RA5F7H
TCP Server: localhost:5141
========================================
Connected to TCP server at localhost:5141
Windows Log Client started successfully. Press Ctrl+C to stop.
[Windows Client] Sent: <134> WIN-EQ5V3RA5F7H Microsoft-Windows-Security-Auditing: A user account was successfully logged on. Account Name: Motadata
[Windows Client] Sent: <134> WIN-EQ5V3RA5F7H Application: The application explorer.exe started successfully
...
```

## Step 5: Stop the Services

Press `Ctrl+C` in each terminal window. The services will gracefully shutdown:

```
^C
Shutting down Linux Log Client...
[Linux Client] Stopping log generation
[Linux Client] Client stopped
Linux Log Client stopped successfully.
```

## Testing Without a TCP Server

If you don't have a TCP server running, the clients will show connection errors but will attempt to reconnect:

```
[Linux Client] Error sending log: not connected to server
Attempting to reconnect (attempt 1/3)...
failed to connect to localhost:5140: dial tcp [::1]:5140: connect: connection refused
Attempting to reconnect (attempt 2/3)...
...
```

This is normal behavior - the clients will keep trying to send logs and reconnect automatically.

## Setting Up a Simple TCP Server for Testing

If you want to test the log clients, you can use `netcat` to create a simple TCP server:

**For Linux Client (port 5140):**
```bash
nc -l 5140
```

**For Windows Client (port 5141):**
```bash
nc -l 5141
```

You'll see the JSON-formatted logs appear in the netcat terminal:

```json
{"message": "<86> aiops9242 sshd[12345]: Accepted password for motadata from 192.168.1.42 port 54321 ssh2"}
{"message": "<86> aiops9242 kernel: [1234.567890] CPU2: Core temperature above threshold, cpu clock throttled"}
...
```

## Troubleshooting

### "command not found" error
Make sure you've built the binaries first with `./build.sh`

### "permission denied" error
Make the build script executable:
```bash
chmod +x build.sh
```

### "failed to read configuration file" error
Make sure you're running the command from the project root directory, or provide the full path to the config file:
```bash
./bin/linux-log-client -config /full/path/to/configs/linux-client-config.yaml
```

### Connection refused errors
This is normal if you don't have a TCP server running on the configured port. The clients will keep trying to reconnect.

## Next Steps

- See [EXAMPLES.md](EXAMPLES.md) for detailed examples of generated logs
- See [README.md](README.md) for complete documentation
- Modify the configuration files to point to your actual log collector
- Integrate with your log management system

