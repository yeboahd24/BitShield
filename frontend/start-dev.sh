#!/bin/bash

echo "🚀 Starting Fraud Engine Frontend Development Server..."

# Check if Node.js is installed
if ! command -v node &> /dev/null; then
    echo "❌ Node.js is not installed. Please install Node.js (v16 or higher)"
    exit 1
fi

# Check if we're in the frontend directory
if [ ! -f "package.json" ]; then
    echo "❌ Please run this script from the frontend directory"
    exit 1
fi

# Install dependencies if node_modules doesn't exist
if [ ! -d "node_modules" ]; then
    echo "📦 Installing dependencies..."
    npm install
fi

# Start the development server
echo "🌟 Starting Angular development server..."
echo "📱 Frontend will be available at: http://localhost:4200"
echo "🔗 Make sure your backend API is running at: http://localhost:8080"
echo ""
echo "Press Ctrl+C to stop the server"

npm start