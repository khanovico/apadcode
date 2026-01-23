.PHONY: frontend-dev frontend-build frontend-install frontend-preview
.PHONY: portal-backend-dev portal-backend-build portal-backend-test portal-backend-install portal-backend-run portal-backend-swagger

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
portal-backend-install:
	cd $(BACKEND_DIR) && go mod tidy

# Build backend binary
portal-backend-build:
	cd $(BACKEND_DIR) && go mod tidy && go build -o bin/portal-backend .

# Run backend tests
portal-backend-test:
	cd $(BACKEND_DIR) && go test -v ./...


# Run backend server in development mode
portal-backend-dev:
	doppler run -- bash -c "cd $(BACKEND_DIR) && go run ."

# Run backend server
portal-backend-run:
	cd $(BACKEND_DIR) && \
	swag init --parseDependency --parseInternal --generalInfo main.go --output docs && \
	go mod tidy && \
	go build -o bin/portal-backend . && doppler run -- bash -c "go run ."

# Generate Swagger docs
portal-backend-swagger:
	cd $(BACKEND_DIR) && swag init --parseDependency --parseInternal --generalInfo main.go --output docs
