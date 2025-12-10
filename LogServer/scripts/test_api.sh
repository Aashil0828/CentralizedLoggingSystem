#!/bin/bash

# Test script for Log Server API
# Make sure the server is running before executing this script

BASE_URL="http://localhost:8080"

echo "========================================="
echo "Log Server API Test Script"
echo "========================================="
echo ""

# Test 1: Health Check
echo "1. Testing Health Check..."
curl -s "${BASE_URL}/health" | jq '.'
echo -e "\n"

# Test 2: Ingest Linux Login Log
echo "2. Ingesting Linux Login Log..."
curl -s -X POST "${BASE_URL}/api/v1/ingest" \
  -H "Content-Type: application/json" \
  -d '{
    "service": "linux_login",
    "level": "info",
    "username": "root",
    "message": "SSH login successful from 192.168.1.100",
    "is_blacklisted": false,
    "metadata": {
      "ip": "192.168.1.100",
      "port": 22
    }
  }' | jq '.'
echo -e "\n"

# Test 3: Ingest Windows Logout Log
echo "3. Ingesting Windows Logout Log..."
curl -s -X POST "${BASE_URL}/api/v1/ingest" \
  -H "Content-Type: application/json" \
  -d '{
    "service": "windows_logout",
    "level": "info",
    "username": "admin",
    "message": "User logged out successfully",
    "is_blacklisted": false
  }' | jq '.'
echo -e "\n"

# Test 4: Ingest Error Log
echo "4. Ingesting Error Log..."
curl -s -X POST "${BASE_URL}/api/v1/ingest" \
  -H "Content-Type: application/json" \
  -d '{
    "service": "linux_login",
    "level": "error",
    "username": "hacker",
    "message": "Failed login attempt - invalid credentials",
    "is_blacklisted": true,
    "metadata": {
      "ip": "10.0.0.50",
      "attempts": 5
    }
  }' | jq '.'
echo -e "\n"

# Test 5: Ingest Warning Log
echo "5. Ingesting Warning Log..."
curl -s -X POST "${BASE_URL}/api/v1/ingest" \
  -H "Content-Type: application/json" \
  -d '{
    "service": "linux_login",
    "level": "warn",
    "username": "root",
    "message": "Multiple login attempts detected",
    "is_blacklisted": false
  }' | jq '.'
echo -e "\n"

# Wait a moment for logs to be indexed
sleep 1

# Test 6: Query All Logs
echo "6. Querying All Logs (limit 10)..."
curl -s "${BASE_URL}/api/v1/logs?limit=10" | jq '.'
echo -e "\n"

# Test 7: Query by Service
echo "7. Querying Logs by Service (linux_login)..."
curl -s "${BASE_URL}/api/v1/logs?service=linux_login" | jq '.'
echo -e "\n"

# Test 8: Query by Level
echo "8. Querying Logs by Level (error)..."
curl -s "${BASE_URL}/api/v1/logs?level=error" | jq '.'
echo -e "\n"

# Test 9: Query by Username
echo "9. Querying Logs by Username (root)..."
curl -s "${BASE_URL}/api/v1/logs?username=root" | jq '.'
echo -e "\n"

# Test 10: Query Blacklisted Logs
echo "10. Querying Blacklisted Logs..."
curl -s "${BASE_URL}/api/v1/logs?is.blacklisted=true" | jq '.'
echo -e "\n"

# Test 11: Combined Filters
echo "11. Querying with Combined Filters (service=linux_login&level=warn)..."
curl -s "${BASE_URL}/api/v1/logs?service=linux_login&level=warn" | jq '.'
echo -e "\n"

# Test 12: Query with Sorting
echo "12. Querying with Sorting (sort by timestamp descending, limit 3)..."
curl -s "${BASE_URL}/api/v1/logs?sort=-timestamp&limit=3" | jq '.'
echo -e "\n"

echo "========================================="
echo "Test Script Completed!"
echo "========================================="

