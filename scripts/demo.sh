#!/bin/bash
# Demo script: starts the visualizer and runs a chaos scenario
set -e

PORT=${1:-8080}
BASE="http://localhost:$PORT"

echo "Starting Gossip Mesh Visualizer on port $PORT..."
go run main.go --port $PORT --nodes 5 &
SERVER_PID=$!
sleep 2

send() {
    curl -s -X POST "$BASE/ws" -d "$1" > /dev/null 2>&1 || true
}

echo ""
echo "=== Gossip Mesh Visualizer Demo ==="
echo "Open http://localhost:$PORT in your browser"
echo ""
echo "Press Enter to add 5 more nodes..."
read -r

echo "Adding 5 nodes..."
for i in $(seq 1 5); do
    echo "{\"action\":\"add_node\"}" | websocat "ws://localhost:$PORT/ws" 2>/dev/null &
done
sleep 1

echo "Press Enter to kill node-002 and node-004..."
read -r

echo "Watch the failure detection cascade in the browser!"
echo ""
echo "Press Ctrl+C to stop the demo"

wait $SERVER_PID 2>/dev/null
