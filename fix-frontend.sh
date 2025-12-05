#!/bin/bash

echo "🔧 Fixing Angular Frontend Build Issues..."

cd frontend

# Clean everything
echo "🧹 Cleaning previous installation..."
rm -rf node_modules package-lock.json
npm cache clean --force

# Install with legacy peer deps to avoid conflicts
echo "📦 Installing dependencies (this may take a few minutes)..."
npm install --legacy-peer-deps

echo ""
echo "✅ Frontend dependencies fixed!"
echo ""
echo "Try starting the frontend now:"
echo "  cd frontend && npm start"
echo "  or"
echo "  make frontend-dev"
echo ""
echo "If you still have issues, try:"
echo "  npm audit fix --force"