#!/bin/bash

echo "🐳 Starting Frontend with Docker (dev mode)..."

# Kill any existing containers
docker rm -f frontend-dev 2>/dev/null || true

# Build and run frontend in development mode using Docker
docker run --rm \
  --name frontend-dev \
  -p 4200:4200 \
  -v "$(pwd)/frontend:/app" \
  -w /app \
  node:18-alpine \
  sh -c "
    echo '📦 Installing dependencies...'
    npm install --legacy-peer-deps --silent
    echo '🚀 Starting Angular dev server...'
    npx ng serve --host 0.0.0.0 --port 4200 --disable-host-check --poll 2000
  "