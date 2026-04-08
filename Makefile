.PHONY: dev dev-backend dev-frontend build deploy

# Run both backend and frontend for development
dev:
	@echo "Start backend: make dev-backend"
	@echo "Start frontend: make dev-frontend"
	@echo "(Run in separate terminals)"

dev-backend:
	go run main.go

dev-frontend:
	cd frontend && npm run dev

build:
	go build -o dnd .
	cd frontend && npm run build

# Deploy to Fly.io
deploy:
	fly deploy --remote-only
