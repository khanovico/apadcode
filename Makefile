.PHONY: frontend-dev frontend-build frontend-install frontend-preview
.PHONY: backend-dev backend-build backend-test backend-install backend-run

FRONTEND_DIR := app-frontend
BACKEND_DIR := app-backend/portal-backend

# Install frontend dependencies
frontend-install:
	doppler run -- bash -c "cd $(FRONTEND_DIR) && npm install"

# Run frontend development server
frontend-dev:
	doppler run -- bash -c "cd $(FRONTEND_DIR) && npm run dev"

# Build frontend for production
frontend-build:
	doppler run -- bash -c "cd $(FRONTEND_DIR) && npm run build"

# Preview frontend production build
frontend-preview:
	doppler run -- bash -c "cd $(FRONTEND_DIR) && npm run preview"

# Install backend dependencies and update go.mod
backend-install:
	cd $(BACKEND_DIR) && go mod tidy

# Build backend binary
backend-build:
	cd $(BACKEND_DIR) && go mod tidy && go build -o bin/portal-backend .

# Run backend tests
backend-test:
	cd $(BACKEND_DIR) && go test -v ./...

# Run backend server
backend-run:
	doppler run -- bash -c "cd $(BACKEND_DIR) && go run ."

# Run backend server in development mode
backend-dev:
	doppler run -- bash -c "cd $(BACKEND_DIR) && go run ."
