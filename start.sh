#!/bin/sh
set -e

mkdir -p /app/backend/data

echo "Starting backend server..."
cd /app/backend
./main &
BACKEND_PID=$!

echo "Starting nginx..."
nginx -g 'daemon off;' &
NGINX_PID=$!

echo "All services started."
echo "  - Backend (Go/Gin): http://localhost:8000"
echo "  - Frontend (Nginx): http://localhost:80"
echo "  - SQLite database: /app/backend/data/xiangqi.db"

wait
