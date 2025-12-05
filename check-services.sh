#!/bin/bash

echo "🔍 Checking running services..."

# Check if backend is running
if curl -s http://localhost:8080/health > /dev/null 2>&1; then
    echo "✅ Backend API: Running on http://localhost:8080"
else
    echo "❌ Backend API: Not running on http://localhost:8080"
fi

# Check if frontend is running
if curl -s http://localhost:4200 > /dev/null 2>&1; then
    echo "✅ Frontend: Running on http://localhost:4200"
else
    echo "❌ Frontend: Not running on http://localhost:4200"
fi

# Check ports
echo ""
echo "📊 Port status:"
netstat -tln 2>/dev/null | grep -E ':(8080|4200) ' || echo "No services found on ports 8080 or 4200"

# Check processes
echo ""
echo "🔄 Running processes:"
ps aux | grep -E "(ng serve|go run)" | grep -v grep || echo "No Angular or Go processes found"