# Log Client Microservices

This project contains two independent microservices that generate and send realistic system logs:
- **Linux Log Client**: Generates Linux system logs (syslog, login/logout audits)
- **Windows Log Client**: Generates Windows system logs (login/logout audits, event logs, file audits, user audits)

## Architecture

The project is structured as follows:

```
LogClient/
├── cmd/
│   ├── linux-log-client/      # Linux microservice entry point
│   │   └── main.go
│   └── windows-log-client/    # Windows microservice entry point
│       └── main.go
├── internal/
│   ├── common/                # Shared TCP sender functionality
│   │   └── tcp_sender.go
│   ├── config/                # Configuration management
│   │   └── config.go
│   ├── linux/                 # Linux-specific log generation
│   │   ├── client.go
│   │   └── log_generator.go
│   └── windows/               # Windows-specific log generation
│       ├── client.go
│       └── log_generator.go
├── configs/                   # Configuration files
│   ├── linux-client-config.yaml
│   └── windows-client-config.yaml
└── bin/                       # Compiled binaries (generated)
```

## Features

### Linux Log Client
Generates the following log types:
- **Syslog**: Kernel messages, cron jobs, authentication events
- **Login Audit**: Successful and failed login attempts
- **Logout Audit**: Session termination events

Example log:
```json
{"message": "<86> aiops9242 sudo: pam_unix(sudo:session): session opened for user root(uid=0) by motadata(uid=1000)"}
```

### Windows Log Client
Generates the following log types:
- **Login Audit**: Successful and failed login attempts
- **Logout Audit**: Session termination events
- **Event Logs**: Application and system events
- **File Audit**: File access operations (read/write/delete)
- **User Audit**: User account management events

Example log:
```json
{"message": "<134> WIN-EQ5V3RA5F7H Microsoft-Windows-Security-Auditing: A user account was successfully logged on. Account Name: Motadata"}
```

## Configuration

Each microservice uses a YAML configuration file to specify:
- **Hostname**: The hostname that appears in generated logs
- **TCP Address**: The server address to send logs to
- **TCP Port**: The server port to send logs to

### Linux Client Configuration (`configs/linux-client-config.yaml`)
```yaml
service:
  hostname: "aiops9242"
  type: "linux"

network:
  tcp_address: "localhost"
  tcp_port: 5140
```

### Windows Client Configuration (`configs/windows-client-config.yaml`)
```yaml
service:
  hostname: "WIN-EQ5V3RA5F7H"
  type: "windows"

network:
  tcp_address: "localhost"
  tcp_port: 5141
```

## Building

Build both microservices:

```bash
# Build Linux log client
go build -o bin/linux-log-client ./cmd/linux-log-client

# Build Windows log client
go build -o bin/windows-log-client ./cmd/windows-log-client
```

Or build both at once:

```bash
go build -o bin/linux-log-client ./cmd/linux-log-client && \
go build -o bin/windows-log-client ./cmd/windows-log-client
```

## Running

### Linux Log Client

Run with default configuration:
```bash
./bin/linux-log-client
```

Run with custom configuration:
```bash
./bin/linux-log-client -config /path/to/custom-config.yaml
```

### Windows Log Client

Run with default configuration:
```bash
./bin/windows-log-client
```

Run with custom configuration:
```bash
./bin/windows-log-client -config /path/to/custom-config.yaml
```

### Running Both Microservices Simultaneously

You can run both microservices at the same time in separate terminals:

**Terminal 1:**
```bash
./bin/linux-log-client
```

**Terminal 2:**
```bash
./bin/windows-log-client
```

## Log Generation Behavior

- Both clients generate logs every **1-2 seconds** (randomized interval)
- Logs are sent to the configured TCP server in **JSON format**
- Each log message contains dynamic elements that change with time:
  - Process IDs
  - IP addresses
  - Port numbers
  - Timestamps
  - Session IDs
  - User IDs
  - Random hashes
- The clients automatically attempt to reconnect if the TCP connection is lost

## Stopping the Services

Press `Ctrl+C` in the terminal where the service is running. The service will gracefully shutdown and close the TCP connection.

## Dependencies

- Go 1.25 or higher
- `gopkg.in/yaml.v3` - YAML configuration parsing

## Code Quality

The codebase follows these principles:
- **Modular design**: Separate packages for common, config, linux, and windows functionality
- **Clean code**: Proper naming conventions with full variable names (no abbreviations)
- **Configurability**: All network settings configurable via YAML files
- **Error handling**: Comprehensive error handling with automatic reconnection
- **Graceful shutdown**: Proper cleanup on termination signals

