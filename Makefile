.PHONY: dev build backend frontend install setup

# Setup everything
setup: install
	@echo "✅ Setup selesai! Jalankan 'make dev' untuk mulai."

# Install dependencies
install:
	@echo "📦 Installing backend dependencies..."
	cd backend && go mod tidy
	@echo "📦 Installing frontend dependencies..."
	cd frontend && npm install
	@echo "✅ Dependencies terinstall!"

# Run both backend & frontend in development
dev:
	@echo "🚀 Starting development servers..."
	@make -j2 backend frontend

# Run backend only
backend:
	@echo "🔧 Backend running on :8080"
	cd backend && go run cmd/main.go

# Run frontend only
frontend:
	@echo "🎨 Frontend running on :5173"
	cd frontend && npm run dev

# Build for production
build: build-backend build-frontend

build-backend:
	@echo "🏗️  Building backend..."
	cd backend && go build -o ../dist/server cmd/main.go
	@echo "✅ Backend built: dist/server"

build-frontend:
	@echo "🏗️  Building frontend..."
	cd frontend && npm run build
	@echo "✅ Frontend built: frontend/build"

# Create first admin (run once)
seed:
	@echo "Creating admin user..."
	curl -X POST http://localhost:8080/api/auth/register \
		-H "Content-Type: application/json" \
		-d '{"username":"admin","password":"admin123"}'
	@echo "\n✅ Admin created! Username: admin, Password: admin123"

# Clean build artifacts
clean:
	rm -rf dist/
	rm -rf frontend/.svelte-kit/
	rm -rf frontend/build/
	rm -f backend/portfolio.db
