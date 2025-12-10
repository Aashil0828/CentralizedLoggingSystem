#!/bin/bash

# Docker Build Script for LogClient
# This script builds Docker images for both Linux and Windows log clients

set -e  # Exit on error

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

# Image names and tags
LINUX_IMAGE="linux-log-client"
WINDOWS_IMAGE="windows-log-client"
TAG="${TAG:-latest}"

# Functions
print_header() {
    echo -e "${BLUE}========================================${NC}"
    echo -e "${BLUE}$1${NC}"
    echo -e "${BLUE}========================================${NC}"
}

print_success() {
    echo -e "${GREEN}✓ $1${NC}"
}

print_error() {
    echo -e "${RED}✗ $1${NC}"
}

print_info() {
    echo -e "${YELLOW}→ $1${NC}"
}

# Check if Docker is installed and running
check_docker() {
    print_info "Checking Docker installation..."

    if ! command -v docker &> /dev/null; then
        print_error "Docker is not installed. Please install Docker first."
        exit 1
    fi

    if ! docker info &> /dev/null; then
        print_error "Docker daemon is not running or you don't have permission."
        print_info "Try running: sudo usermod -aG docker \$USER"
        print_info "Then log out and log back in, or run this script with sudo."
        exit 1
    fi

    print_success "Docker is installed and running"
}

# Check Docker Hub authentication
check_docker_auth() {
    print_info "Checking Docker Hub authentication..."

    if docker info 2>/dev/null | grep -q "Username:"; then
        USERNAME=$(docker info 2>/dev/null | grep "Username:" | awk '{print $2}')
        print_success "Logged in as: $USERNAME"
    else
        print_info "Not logged in to Docker Hub (anonymous mode)"
        print_info "You may encounter rate limit errors (100 pulls per 6 hours)"
        echo ""
        read -p "Do you want to login now? [y/N]: " -n 1 -r
        echo ""
        if [[ $REPLY =~ ^[Yy]$ ]]; then
            if [ -f "./docker-login.sh" ]; then
                ./docker-login.sh
            else
                print_info "Running: docker login"
                docker login
            fi
        else
            print_info "Continuing without authentication..."
            print_info "If you encounter rate limits, run: ./docker-login.sh"
        fi
    fi
}

# Build Linux client image
build_linux() {
    print_header "Building Linux Log Client Image"
    
    print_info "Building ${LINUX_IMAGE}:${TAG}..."
    docker build -f Dockerfile.linux -t "${LINUX_IMAGE}:${TAG}" .
    
    print_success "Linux image built successfully: ${LINUX_IMAGE}:${TAG}"
}

# Build Windows client image
build_windows() {
    print_header "Building Windows Log Client Image"
    
    print_info "Building ${WINDOWS_IMAGE}:${TAG}..."
    docker build -f Dockerfile.windows -t "${WINDOWS_IMAGE}:${TAG}" .
    
    print_success "Windows image built successfully: ${WINDOWS_IMAGE}:${TAG}"
}

# Build both images
build_all() {
    print_header "Building All Docker Images"
    
    build_linux
    echo ""
    build_windows
    
    echo ""
    print_success "All images built successfully!"
}

# Build using docker-compose
build_compose() {
    print_header "Building with Docker Compose"
    
    if ! command -v docker-compose &> /dev/null; then
        print_error "docker-compose is not installed."
        exit 1
    fi
    
    print_info "Building images with docker-compose..."
    docker-compose build
    
    print_success "Docker Compose build completed successfully!"
}

# List built images
list_images() {
    print_header "Built Images"
    
    echo ""
    docker images | grep -E "REPOSITORY|linux-log-client|windows-log-client"
    echo ""
}

# Show usage
usage() {
    echo "Usage: $0 [OPTIONS]"
    echo ""
    echo "Options:"
    echo "  -l, --linux       Build only Linux client image"
    echo "  -w, --windows     Build only Windows client image"
    echo "  -a, --all         Build both images (default)"
    echo "  -c, --compose     Build using docker-compose"
    echo "  -t, --tag TAG     Specify image tag (default: latest)"
    echo "  -h, --help        Show this help message"
    echo ""
    echo "Examples:"
    echo "  $0                    # Build both images with 'latest' tag"
    echo "  $0 -l                 # Build only Linux image"
    echo "  $0 -t v1.0.0          # Build with custom tag"
    echo "  $0 -c                 # Build using docker-compose"
    echo ""
}

# Main script
main() {
    local build_type="all"
    
    # Parse command line arguments
    while [[ $# -gt 0 ]]; do
        case $1 in
            -l|--linux)
                build_type="linux"
                shift
                ;;
            -w|--windows)
                build_type="windows"
                shift
                ;;
            -a|--all)
                build_type="all"
                shift
                ;;
            -c|--compose)
                build_type="compose"
                shift
                ;;
            -t|--tag)
                TAG="$2"
                shift 2
                ;;
            -h|--help)
                usage
                exit 0
                ;;
            *)
                print_error "Unknown option: $1"
                usage
                exit 1
                ;;
        esac
    done
    
    # Check Docker
    check_docker

    echo ""

    # Check authentication (skip for compose as it might use different registry)
    if [ "$build_type" != "compose" ]; then
        check_docker_auth
        echo ""
    fi
    
    # Build based on type
    case $build_type in
        linux)
            build_linux
            ;;
        windows)
            build_windows
            ;;
        all)
            build_all
            ;;
        compose)
            build_compose
            ;;
    esac
    
    echo ""
    list_images
    
    echo ""
    print_header "Next Steps"
    echo ""
    echo "To run the containers:"
    echo "  docker-compose up -d"
    echo ""
    echo "To view logs:"
    echo "  docker-compose logs -f"
    echo ""
    echo "To stop containers:"
    echo "  docker-compose down"
    echo ""
}

# Run main function
main "$@"

