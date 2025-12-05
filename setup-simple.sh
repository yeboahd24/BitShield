#!/bin/bash

echo "🚀 Setting up Fraud Engine with Frontend..."

# Check for required tools
echo "📋 Checking prerequisites..."

if ! command -v docker &> /dev/null; then
    echo "❌ Docker is not installed. Please install Docker first."
    exit 1
fi

if ! command -v node &> /dev/null; then
    echo "❌ Node.js is not installed. Please install Node.js (v16+) first."
    exit 1
fi

echo "✅ Prerequisites check passed!"

# Install frontend dependencies
echo "📦 Installing frontend dependencies..."
cd frontend && npm install
cd ..

# Start database services
echo "🐳 Starting database services..."
docker compose up -d postgres redis

# Wait for database
echo "⏳ Waiting for database to be ready..."
sleep 15

# Run migrations
echo "🗃️ Setting up database schema..."
docker compose exec -T postgres psql -U postgres -d fraudengine < sql/schema.sql

echo ""
echo "✅ Setup complete! 🎉"
echo ""
echo "Next steps:"
echo "  make start     # Start full application (Docker)"
echo "  make dev-full  # Start in development mode"
echo ""
echo "URLs:"
echo "  Frontend: http://localhost:4200"
echo "  Backend:  http://localhost:8080"
echo ""
echo "Happy fraud detection! 🛡️"