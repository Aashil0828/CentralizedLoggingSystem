#!/bin/bash

# Build script for Log Client microservices

set -e

echo "Building Log Client Microservices..."
echo ""

# Create bin directory if it doesn't exist
mkdir -p bin

# Build Linux Log Client
echo "Building Linux Log Client..."
go build -o bin/linux-log-client ./cmd/linux-log-client
echo "✓ Linux Log Client built successfully: bin/linux-log-client"
echo ""

# Build Windows Log Client
echo "Building Windows Log Client..."
go build -o bin/windows-log-client ./cmd/windows-log-client
echo "✓ Windows Log Client built successfully: bin/windows-log-client"
echo ""

echo "All microservices built successfully!"
echo ""
echo "To run the services:"
echo "  Linux:   ./bin/linux-log-client"
echo "  Windows: ./bin/windows-log-client"

