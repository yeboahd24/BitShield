# Makefile Reference - Fraud Engine

## 🚀 Quick Commands

### Essential Commands
```bash
make setup      # First time setup (install deps + migrate)
make start      # Start everything with Docker
make dev-full   # Development mode (hot reload)
make stop       # Stop all services
make status     # Check if services are running
```

## 📋 All Available Commands

### 🔧 Main Development
| Command | Description |
|---------|-------------|
| `make setup` | First time setup - installs frontend deps and runs migrations |
| `make start` | Start full application with Docker (production-like) |
| `make stop` | Stop all Docker services |
| `make dev-full` | Start both backend and frontend in development mode |
| `make status` | Health check - shows which services are running |

### 🎯 Individual Services  
| Command | Description |
|---------|-------------|
| `make backend-only` | Start backend only in development mode |
| `make frontend-only` | Start frontend only in development mode |

### 🎨 Frontend Management
| Command | Description |
|---------|-------------|
| `make frontend-install` | Install frontend dependencies |
| `make frontend-dev` | Start frontend development server |
| `make frontend-build` | Build frontend for production |
| `make frontend-clean` | Clean frontend node_modules and dist |

### 🏗️ Backend Development
| Command | Description |
|---------|-------------|
| `make build` | Build backend binary |
| `make run` | Build and run backend |
| `make dev` | Run backend in development mode |
| `make test` | Run backend tests |
| `make sqlc` | Generate SQLC code |
| `make migrate` | Run database migrations |

### 🐳 Docker Commands
| Command | Description |
|---------|-------------|
| `make docker-build` | Build Docker images |
| `make docker-up` | Start services with Docker Compose |
| `make docker-down` | Stop Docker services |
| `make logs` | View Docker logs |

### 🔍 Health & Monitoring
| Command | Description |
|---------|-------------|
| `make check-backend` | Check if backend is responding |
| `make check-frontend` | Check if frontend is responding |
| `make status` | Check both backend and frontend |

### 🧹 Cleanup
| Command | Description |
|---------|-------------|
| `make clean` | Clean backend build artifacts |
| `make frontend-clean` | Clean frontend dependencies |

## 🎯 Common Workflows

### First Time Setup
```bash
make setup
make start
# Visit: http://localhost:4200
```

### Daily Development
```bash
make dev-full
# Backend: http://localhost:8080
# Frontend: http://localhost:4200
```

### Production Deployment
```bash
make start
# Uses Docker for all services
```

### Troubleshooting
```bash
make stop
make start
make status
```

### Frontend Development
```bash
make frontend-only
# Hot reload on: http://localhost:4200
```

### Backend Development
```bash
make backend-only
# API on: http://localhost:8080
```

## 📍 Service URLs

- **Frontend Dashboard**: http://localhost:4200
- **Backend API**: http://localhost:8080
- **API Health**: http://localhost:8080/health
- **PostgreSQL**: localhost:5432
- **Redis**: localhost:6379

## 💡 Tips

- Use `make dev-full` for active development
- Use `make start` for testing the full Docker setup
- Use `make status` to check what's running
- Frontend hot-reloads automatically in development mode
- Backend restarts automatically with `make dev`