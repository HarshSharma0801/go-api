#!/bin/bash

# ==============================================================================
# Quick Start Script for Go API Schema Generation Demo
#
# Description:
# This script provides a quick way to get started with the API schema demo.
# It handles starting the server and running demonstrations.
#
# Usage:
# ./quick_start.sh [server|demo|stop]
# ==============================================================================

COMMAND=${1:-help}
SERVER_PID_FILE=".server.pid"

show_help() {
    echo "🚀 Go API Schema Generation - Quick Start"
    echo "========================================="
    echo ""
    echo "Usage: ./quick_start.sh [command]"
    echo ""
    echo "Commands:"
    echo "  server    - Start the API server in background"
    echo "  demo      - Run complete demonstration (starts server if needed)"
    echo "  stop      - Stop the API server"
    echo "  status    - Check server status"
    echo "  help      - Show this help message"
    echo ""
    echo "Examples:"
    echo "  ./quick_start.sh server    # Start server"
    echo "  ./quick_start.sh demo      # Run complete demo"
    echo "  ./quick_start.sh stop      # Stop server"
    echo ""
}

start_server() {
    echo "🚀 Starting API server..."
    
    # Check if server is already running
    if [ -f "$SERVER_PID_FILE" ] && kill -0 "$(cat $SERVER_PID_FILE)" 2>/dev/null; then
        echo "✅ Server is already running (PID: $(cat $SERVER_PID_FILE))"
        return 0
    fi
    
    # Remove stale PID file
    rm -f "$SERVER_PID_FILE"
    
    # Start server in background
    nohup go run cmd/server/main.go > server.log 2>&1 &
    SERVER_PID=$!
    echo $SERVER_PID > "$SERVER_PID_FILE"
    
    echo "📝 Server starting with PID: $SERVER_PID"
    echo "📄 Server logs: server.log"
    
    # Wait for server to be ready
    echo "⏳ Waiting for server to be ready..."
    for i in {1..30}; do
        if curl -s http://localhost:8081/health > /dev/null 2>&1; then
            echo "✅ Server is ready on http://localhost:8081"
            return 0
        fi
        sleep 1
        echo -n "."
    done
    
    echo ""
    echo "❌ Server failed to start or is not responding"
    echo "📄 Check server.log for details"
    return 1
}

stop_server() {
    echo "🛑 Stopping API server..."
    
    if [ -f "$SERVER_PID_FILE" ]; then
        PID=$(cat "$SERVER_PID_FILE")
        if kill -0 "$PID" 2>/dev/null; then
            kill "$PID"
            echo "✅ Server stopped (PID: $PID)"
        else
            echo "⚠️  Server was not running"
        fi
        rm -f "$SERVER_PID_FILE"
    else
        echo "⚠️  No server PID file found"
    fi
    
    # Also try to kill any go processes running the server
    pkill -f "go run cmd/server/main.go" 2>/dev/null && echo "✅ Cleaned up any remaining server processes"
}

check_status() {
    echo "🔍 Checking server status..."
    
    if [ -f "$SERVER_PID_FILE" ] && kill -0 "$(cat $SERVER_PID_FILE)" 2>/dev/null; then
        PID=$(cat "$SERVER_PID_FILE")
        echo "✅ Server is running (PID: $PID)"
        
        if curl -s http://localhost:8081/health > /dev/null 2>&1; then
            echo "✅ Server is responding on http://localhost:8081"
        else
            echo "⚠️  Server process exists but not responding"
        fi
    else
        echo "❌ Server is not running"
    fi
}

run_demo() {
    echo "🎯 Running Complete API Schema Demonstration"
    echo "==========================================="
    
    # Ensure server is running
    if ! curl -s http://localhost:8081/health > /dev/null 2>&1; then
        echo "🚀 Server not running, starting it first..."
        start_server
        if [ $? -ne 0 ]; then
            echo "❌ Failed to start server, cannot run demo"
            exit 1
        fi
    else
        echo "✅ Server is already running"
    fi
    
    echo ""
    echo "🎭 Starting demonstration..."
    echo ""
    
    # Run the complete demo using the client
    go run cmd/client/main.go -mode=demo -url=http://localhost:8081 -schema=schema/api.yml
    
    echo ""
    echo "🎉 Demo completed!"
    echo ""
    echo "📁 Generated files:"
    echo "  - schema/api.yml: Auto-generated OpenAPI specification"
    echo "  - assertion_results.log: Detailed assertion test results"
    echo "  - server.log: Server logs"
    echo ""
    echo "🔧 To stop the server when done:"
    echo "  ./quick_start.sh stop"
}

# Main script logic
case "$COMMAND" in
    "server")
        start_server
        ;;
    "stop")
        stop_server
        ;;
    "status")
        check_status
        ;;
    "demo")
        run_demo
        ;;
    "help"|*)
        show_help
        ;;
esac

