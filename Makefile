.PHONY: build run dev sqlc migrate test docker-build docker-up docker-down clean \
	frontend-install frontend-dev frontend-build frontend-clean \
	dev-full start stop logs

build:
	go build -o bin/fraud-engine ./cmd/api

run: build
	./bin/fraud-engine

dev:
	go run ./cmd/api

sqlc:
	sqlc generate

migrate:
	@echo "🗃️ Running database migrations..."
	@docker compose exec -T postgres psql -U postgres -d fraudengine < sql/schema.sql || \
	docker run --rm --network fraud-engine_default -v $(PWD)/sql/schema.sql:/schema.sql postgres:15 \
	psql -h postgres -U postgres -d fraudengine -f /schema.sql
	@echo "🔄 Running score column migration..."
	@docker compose exec -T postgres psql -U postgres -d fraudengine < sql/migrations/001_add_score_column.sql || \
	docker run --rm --network fraud-engine_default -v $(PWD)/sql/migrations/001_add_score_column.sql:/migration.sql postgres:15 \
	psql -h postgres -U postgres -d fraudengine -f /migration.sql

test:
	go test -v ./test/...

docker-build:
	docker compose build

docker-up:
	docker compose up -d

docker-down:
	docker compose down

clean:
	rm -rf bin/
	go clean

# Frontend commands
frontend-install:
	@echo "📦 Installing frontend dependencies..."
	cd frontend && npm install

frontend-dev:
	@echo "🚀 Starting frontend development server..."
	cd frontend && npm start

frontend-build:
	@echo "🏗️ Building frontend for production..."
	cd frontend && npm run build

frontend-clean:
	@echo "🧹 Cleaning frontend dependencies..."
	cd frontend && rm -rf node_modules dist

# Combined development commands
dev-full: frontend-install
	@echo "🚀 Starting full development environment..."
	@echo "📱 Backend will be at: http://localhost:8080"
	@echo "🎨 Frontend will be at: http://localhost:4200"
	@echo ""
	@echo "Starting backend in background..."
	@make dev &
	@echo "⏳ Waiting for backend to start..."
	@sleep 5
	@echo "🎨 Starting frontend..."
	@cd frontend && npm start

# Simple frontend start
frontend-start: frontend-install
	@echo "🎨 Starting frontend only..."
	@echo "📱 Will be available at: http://localhost:4200"
	@echo "🔗 Make sure backend is running at: http://localhost:8080"
	@cd frontend && npm start

start:
	@echo "🚀 Starting full application with Docker..."
	docker compose up --build

stop:
	@echo "🛑 Stopping all services..."
	docker compose down

logs:
	@echo "📋 Showing application logs..."
	docker compose logs -f

# Development helpers
backend-only:
	@echo "🔧 Starting backend only..."
	@echo "🐳 Starting database services..."
	docker compose up -d postgres redis
	@echo "⏳ Waiting for database to be ready..."
	@sleep 10
	@echo "🗃️ Running database migrations..."
	@make migrate
	@echo "🚀 Starting backend..."
	@make dev

frontend-only: frontend-install
	@echo "🎨 Starting frontend only..."
	@make frontend-dev

# Setup commands
setup: frontend-install
	@echo "📦 Frontend dependencies installed!"
	@echo "🐳 Starting database services..."
	docker compose up -d postgres redis
	@echo "⏳ Waiting for database to be ready..."
	@sleep 10
	@echo "🗃️ Running database migrations..."
	@make migrate
	@echo "✅ Setup complete! Ready to start development."
	@echo ""
	@echo "Next steps:"
	@echo "  make start     # Start full application"
	@echo "  make dev-full  # Start in development mode"

# Health checks
check-backend:
	@echo "🔍 Checking backend health..."
	@curl -f http://localhost:8080/health || echo "❌ Backend not running"

check-frontend:
	@echo "🔍 Checking frontend..."
	@curl -f http://localhost:4200 || echo "❌ Frontend not running"

status: check-backend check-frontend
	@echo "✅ Status check complete"
