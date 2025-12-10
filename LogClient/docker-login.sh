#!/bin/bash

# Docker Login Script
# Helps authenticate with Docker Hub to avoid rate limiting

set -e

# Colors
GREEN='\033[0;32m'
RED='\033[0;31m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m'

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

print_warning() {
    echo -e "${YELLOW}⚠ $1${NC}"
}

# Check if Docker is running
check_docker() {
    if ! docker info &> /dev/null; then
        print_error "Docker daemon is not running or you don't have permission."
        print_info "Try: sudo systemctl start docker"
        exit 1
    fi
}

# Check if already logged in
check_login_status() {
    if docker info 2>/dev/null | grep -q "Username:"; then
        USERNAME=$(docker info 2>/dev/null | grep "Username:" | awk '{print $2}')
        return 0
    else
        return 1
    fi
}

# Show rate limit info
show_rate_limit() {
    print_info "Checking your current rate limit status..."
    echo ""
    
    # Try to get rate limit info
    if command -v curl &> /dev/null && command -v jq &> /dev/null; then
        TOKEN=$(curl -s "https://auth.docker.io/token?service=registry.docker.io&scope=repository:ratelimitpreview/test:pull" | jq -r .token 2>/dev/null)
        if [ -n "$TOKEN" ]; then
            RATE_LIMIT=$(curl -s --head -H "Authorization: Bearer $TOKEN" https://registry-1.docker.io/v2/ratelimitpreview/test/manifests/latest 2>/dev/null | grep -i ratelimit-limit | awk '{print $2}')
            RATE_REMAINING=$(curl -s --head -H "Authorization: Bearer $TOKEN" https://registry-1.docker.io/v2/ratelimitpreview/test/manifests/latest 2>/dev/null | grep -i ratelimit-remaining | awk '{print $2}')
            
            if [ -n "$RATE_LIMIT" ]; then
                echo "Rate Limit: $RATE_LIMIT"
                echo "Remaining: $RATE_REMAINING"
                echo ""
            fi
        fi
    fi
}

# Login with username and password
login_with_password() {
    print_header "Login with Username and Password"
    echo ""
    docker login
}

# Login with access token
login_with_token() {
    print_header "Login with Access Token"
    echo ""
    print_info "To create an access token:"
    print_info "1. Go to https://hub.docker.com/settings/security"
    print_info "2. Click 'New Access Token'"
    print_info "3. Copy the generated token"
    echo ""
    
    read -p "Docker Hub Username: " username
    read -sp "Access Token: " token
    echo ""
    echo ""
    
    if [ -z "$username" ] || [ -z "$token" ]; then
        print_error "Username and token are required"
        exit 1
    fi
    
    echo "$token" | docker login -u "$username" --password-stdin
}

# Main menu
show_menu() {
    print_header "Docker Hub Authentication"
    echo ""
    
    # Check current status
    if check_login_status; then
        print_success "Already logged in as: $USERNAME"
        echo ""
        show_rate_limit
        echo ""
        echo "Options:"
        echo "1. Logout and login again"
        echo "2. Show rate limit status"
        echo "3. Exit"
        echo ""
        read -p "Choose option [1-3]: " choice
        
        case $choice in
            1)
                docker logout
                print_success "Logged out successfully"
                echo ""
                show_menu
                ;;
            2)
                show_rate_limit
                ;;
            3)
                exit 0
                ;;
            *)
                print_error "Invalid option"
                exit 1
                ;;
        esac
    else
        print_warning "You are not logged in to Docker Hub"
        echo ""
        print_info "Docker Hub Rate Limits:"
        echo "  • Anonymous users: 100 pulls per 6 hours"
        echo "  • Authenticated users: 200 pulls per 6 hours"
        echo ""
        
        echo "Options:"
        echo "1. Login with username and password"
        echo "2. Login with access token (recommended)"
        echo "3. Skip (continue as anonymous - may hit rate limits)"
        echo ""
        read -p "Choose option [1-3]: " choice
        
        case $choice in
            1)
                echo ""
                login_with_password
                ;;
            2)
                echo ""
                login_with_token
                ;;
            3)
                print_warning "Continuing as anonymous user"
                print_warning "You may encounter rate limit errors"
                exit 0
                ;;
            *)
                print_error "Invalid option"
                exit 1
                ;;
        esac
    fi
}

# Verify login
verify_login() {
    if check_login_status; then
        echo ""
        print_success "Login successful!"
        print_success "Logged in as: $USERNAME"
        echo ""
        show_rate_limit
        return 0
    else
        echo ""
        print_error "Login failed"
        return 1
    fi
}

# Main script
main() {
    # Check Docker
    check_docker
    
    # Show menu
    show_menu
    
    # Verify login if we attempted to login
    if [ "$choice" != "3" ]; then
        verify_login
    fi
    
    echo ""
    print_header "Next Steps"
    echo ""
    echo "You can now build Docker images without rate limit issues:"
    echo "  docker-compose build"
    echo "  ./docker-build.sh"
    echo "  make docker-build-all"
    echo ""
}

# Run main
main

