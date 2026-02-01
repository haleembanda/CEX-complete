#!/bin/bash

# Function to kill processes on exit
cleanup() {
    echo "Stopping services..."
    kill $(jobs -p)
}
trap cleanup EXIT

echo "Starting Backend (Go)..."
cd backend
export PATH=$HOME/go/bin:$PATH
go run cmd/engine/main.go &
BACKEND_PID=$!

echo "Waiting for Backend to start..."
sleep 2

echo "Starting Frontend (Next.js)..."
cd ../frontend
npm run dev &
FRONTEND_PID=$!

echo "Fusion Observatory Stack is running!"
echo "Frontend: http://localhost:3000"
echo "Backend:  http://localhost:8080"
echo "Press Ctrl+C to stop."

wait
