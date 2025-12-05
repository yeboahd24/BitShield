#!/bin/bash

echo "🧹 Resetting Angular Frontend..."

# Clean existing installation
echo "🗑️ Cleaning existing installation..."
rm -rf node_modules
rm -f package-lock.json

# Clear npm cache
echo "🧽 Clearing npm cache..."
npm cache clean --force

# Reinstall with exact versions
echo "📦 Installing dependencies with exact versions..."
npm install

echo "✅ Frontend reset complete!"
echo ""
echo "Now you can start the frontend with:"
echo "  npm start"
echo "  or"
echo "  make frontend-dev"