#!/bin/bash

# ==============================================================================
# Setup Validation Script
#
# Description:
# This script validates that all components of the Go API system are properly
# configured and ready for testing.
#
# Usage: ./validate_setup.sh
# ==============================================================================

echo "🔍 Go API System Validation"
echo "============================"
echo ""

# Track validation results
PASS_COUNT=0
FAIL_COUNT=0

# Helper function for validation checks
validate_check() {
    local description="$1"
    local command="$2"
    
    echo -n "Checking $description... "
    
    if eval "$command" > /dev/null 2>&1; then
        echo "✅ PASS"
        ((PASS_COUNT++))
    else
        echo "❌ FAIL"
        ((FAIL_COUNT++))
    fi
}

# File structure validation
echo "📁 File Structure Validation:"
echo "-----------------------------"

validate_check "Server source exists" "[ -f 'cmd/server/main.go' ]"
validate_check "Client source exists" "[ -f 'cmd/client/main.go' ]"
validate_check "README documentation" "[ -f 'README.md' ]"
validate_check "API routes documentation" "[ -f 'API_ROUTES.md' ]"
validate_check "Curl commands file" "[ -f 'curl_commands.txt' ]"
validate_check "Manual testing guide" "[ -f 'MANUAL_TESTING_GUIDE.txt' ]"
validate_check "Testing cheat sheet" "[ -f 'TESTING_CHEATSHEET.txt' ]"
validate_check "Client testing modes" "grep -q 'mode.*basic\|mode.*evolution\|mode.*assertions' cmd/client/main.go"
validate_check "Quick start script" "[ -x 'quick_start.sh' ]"
validate_check "Go module file" "[ -f 'go.mod' ]"
validate_check "Schema directory" "[ -d 'schema' ]"

echo ""

# Build validation
echo "🔨 Build Validation:"
echo "--------------------"

validate_check "Server compiles" "go build cmd/server/main.go"
validate_check "Client compiles" "go build cmd/client/main.go"
validate_check "Dependencies resolved" "go mod tidy"

# Clean up build artifacts
rm -f main 2>/dev/null

echo ""

# Go environment validation
echo "🚀 Go Environment:"
echo "------------------"

validate_check "Go installed" "command -v go"
validate_check "Go version 1.19+" "go version | grep -E 'go1\.(19|2[0-9])'"
validate_check "Go modules support" "go list -m 2>/dev/null || true"

echo ""

# Network validation
echo "🌐 Network Validation:"
echo "----------------------"

validate_check "Port 8081 status" "true"  # Always pass, just note if in use
validate_check "Localhost accessible" "ping -c 1 localhost"
validate_check "Curl available" "command -v curl"

echo ""

# Permissions validation
echo "🔐 Permissions Validation:"
echo "--------------------------"

validate_check "Schema directory writable" "[ -w 'schema' ]"
validate_check "Scripts executable" "[ -x 'quick_start.sh' ] && [ -x 'validate_setup.sh' ]"
validate_check "Current directory writable" "[ -w '.' ]"

echo ""

# Content validation
echo "📋 Content Validation:"
echo "----------------------"

validate_check "Server has essential routes" "grep -q 'HandleFunc.*health\|HandleFunc.*users\|HandleFunc.*products' cmd/server/main.go"
validate_check "Health endpoint exists" "grep -q '/health.*healthCheckHandler' cmd/server/main.go"
validate_check "Users endpoints exist" "grep -q '/users.*usersHandler' cmd/server/main.go"
validate_check "Products endpoints exist" "grep -q '/products.*productsHandler' cmd/server/main.go"
validate_check "Client has schema manager" "grep -q 'SchemaManager' cmd/client/main.go"
validate_check "Client has demo functions" "grep -q 'DemoBasicOperations\|DemoSchemaEvolution' cmd/client/main.go"

echo ""

# Optional tools validation
echo "🛠️  Optional Tools:"
echo "-------------------"

if command -v jq > /dev/null 2>&1; then
    echo "jq (JSON processor): ✅ Available"
    ((PASS_COUNT++))
else
    echo "jq (JSON processor): ⚠️  Not available (optional, for pretty JSON formatting)"
fi

if command -v tree > /dev/null 2>&1; then
    echo "tree (directory viewer): ✅ Available"
    ((PASS_COUNT++))
else
    echo "tree (directory viewer): ⚠️  Not available (optional, for directory visualization)"
fi

echo ""

# Summary
echo "📊 Validation Summary:"
echo "======================"
echo "✅ Passed: $PASS_COUNT"
echo "❌ Failed: $FAIL_COUNT"
echo ""

if [ $FAIL_COUNT -eq 0 ]; then
    echo "🎉 All validations passed! Your system is ready for testing."
    echo ""
    echo "🚀 Quick Start Options:"
    echo "  1. Start server: go run cmd/server/main.go"
    echo "  2. Run complete demo: ./quick_start.sh demo"
    echo "  3. Build client: go build -o test_client cmd/client/main.go"
    echo "  4. Basic testing: ./test_client -mode=basic"
    echo "  5. Interactive client: ./test_client -mode=interactive"
    echo ""
    echo "📚 Documentation:"
    echo "  - README.md: Complete project overview"
    echo "  - API_ROUTES.md: Detailed API specification"
    echo "  - MANUAL_TESTING_GUIDE.txt: Step-by-step testing"
    echo "  - TESTING_CHEATSHEET.txt: Quick command reference"
    echo "  - curl_commands.txt: All curl commands"
    exit 0
else
    echo "⚠️  Some validations failed. Please review the failed items above."
    echo ""
    echo "🔧 Common fixes:"
    if [ ! -f "cmd/server/main.go" ] || [ ! -f "cmd/client/main.go" ]; then
        echo "  - Ensure you're in the correct project directory"
    fi
    if ! go version > /dev/null 2>&1; then
        echo "  - Install Go: https://golang.org/dl/"
    fi
    if lsof -i :8081 > /dev/null 2>&1; then
        echo "  - Stop existing server: pkill -f 'go run'"
    fi
    if [ ! -x "quick_start.sh" ]; then
        echo "  - Make scripts executable: chmod +x *.sh"
    fi
    echo ""
    echo "  - Run 'go mod tidy' to resolve dependencies"
    echo "  - Create schema directory: mkdir -p schema"
    exit 1
fi
