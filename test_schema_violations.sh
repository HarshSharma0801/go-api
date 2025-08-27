#!/bin/bash

# Schema Violation Testing Script
# ===============================
# This script demonstrates real schema violations by:
# 1. Creating baseline schema with normal server
# 2. Testing against modified server to show violations

echo "🧪 Schema Violation Testing"
echo "=========================="
echo ""

# Check existing schema
echo "Step 1: Checking existing schema..."
if [ -f "schema/api.yml" ]; then
    echo "✓ Existing schema found - will be preserved"
else
    echo "ℹ No existing schema found - will create new one"
fi

# Build client
echo "Step 2: Building client..."
go build -o test_client cmd/client/main.go

echo ""
echo "Step 3: Make sure you have a NORMAL server running (without -violate flag)"
echo "In Terminal 1, run: go run cmd/server/main.go"
echo ""
read -p "Press Enter when normal server is running on port 8081..."

# Generate baseline schema
echo ""
echo "Step 4: Generating baseline schema with normal server..."
./test_client -mode=health -url=http://localhost:8081

echo ""
echo "Step 5: Schema status. Contents:"
echo "----------------------------------------"
if [ -f "schema/api.yml" ]; then
    cat schema/api.yml | grep -A 15 "properties:"
else
    echo "No schema file found"
fi
echo "----------------------------------------"

echo ""
echo "Step 6: Now STOP the current server (Ctrl+C in Terminal 1)"
echo "         Then START server with violation flag:"
echo "         go run cmd/server/main.go -violate"
echo ""
read -p "Press Enter when violation server is running..."

# Test against violation server
echo ""
echo "Step 7: Testing against modified server (should show violations)..."
echo "====================================================================="
./test_client -mode=health -url=http://localhost:8081

echo ""
echo "✅ Test completed!"
echo ""
echo "Expected results:"
echo "- SCHEMA VIOLATION: Field 'date' removed from GET /health"
echo "- SCHEMA UPDATE: New field 'timestamp' added to GET /health"
echo "- SCHEMA UPDATE: New field 'version' added to GET /health"

# Cleanup
rm -f test_client

echo ""
echo "🎯 The system now detects:"
echo "   ✅ Field additions (logged as SCHEMA UPDATE)"
echo "   ✅ Field removals (logged as SCHEMA VIOLATION)"
echo "   ✅ Type changes (logged as SCHEMA VIOLATION)"
echo ""

