# 🚀 Quick Start Guide - Fraud Engine with Frontend

## One-Command Setup

```bash
# First time setup
make setup

# Start everything (Docker - Recommended)
make start
```

**That's it!** 🎉

- Frontend: http://localhost:4200
- Backend API: http://localhost:8080
- Database: PostgreSQL on port 5432
- Redis: On port 6379

## Development Commands

### 🔧 Full Development Environment
```bash
# Start both backend and frontend in development mode
make dev-full
```

### 🎯 Individual Services
```bash
# Backend only
make backend-only

# Frontend only  
make frontend-only
```

### 🐳 Docker Commands
```bash
# Start with Docker (production-like)
make start

# Stop all services
make stop

# View logs
make logs
```

### 🛠️ Frontend Management
```bash
# Install frontend dependencies
make frontend-install

# Build for production
make frontend-build

# Clean frontend
make frontend-clean
```

### 📊 Health Checks
```bash
# Check if services are running
make status

# Check backend only
make check-backend

# Check frontend only  
make check-frontend
```

## Quick Test Workflow

1. **Start everything**: `make start`
2. **Open frontend**: http://localhost:4200
3. **Go to Evaluate page**
4. **Click "High Amount Transaction" sample**
5. **Hit "Evaluate"** - See fraud detection in action! 🛡️

## Troubleshooting

```bash
# If services are stuck
make stop
make start

# If frontend issues
make frontend-clean
make frontend-install

# Check what's running
make status
```

## Development Workflow

```bash
# Day 1 - First time
make setup
make start

# Daily development
make dev-full  # or make start for Docker

# When done
make stop
```

That's it! Super simple. 🚀