#!/bin/bash

echo "🎨 Starting Angular Frontend..."

cd frontend

# Check if node_modules exists
if [ ! -d "node_modules" ]; then
    echo "📦 Installing dependencies first..."
    npm install --legacy-peer-deps
fi

echo "🚀 Starting development server..."
echo "🌐 Frontend will be available at: http://localhost:4200"
echo "🔗 Make sure your backend is running at: http://localhost:8080"
echo ""
echo "Press Ctrl+C to stop"
echo ""

# Start with more specific options for WSL compatibility
npx ng serve --host localhost --port 4200 --disable-host-check --poll 2000