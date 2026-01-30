.PHONY: portal-frontend-dev portal-frontend-build portal-frontend-install portal-frontend-preview
.PHONY: portal-backend-dev portal-backend-build portal-backend-test portal-backend-install portal-backend-run portal-backend-swagger portal-backend-email-service
.PHONY: portal-backend-evaluation-service portal-backend-email-service agent-install agent-run agent-run-livekit
.PHONY: docker-env-dev docker-up

PORTAL_FRONTEND_DIR := portal-frontend
PANEL_FRONTEND_DIR := panel-frontend
BACKEND_DIR := app-backend/portal-backend
AGENT_DIR := app-backend/interview-ai
DOCKER_ENV_FILE := .env.docker

# Install frontend dependencies
portal-frontend-install:
	doppler run -- bash -c "cd $(PORTAL_FRONTEND_DIR) && npm install"

# Run frontend development server
portal-frontend-dev:
	doppler run -- bash -c "cd $(PORTAL_FRONTEND_DIR) && npm run dev"

# Build frontend for production
portal-frontend-build:
	doppler run -- bash -c "cd $(PORTAL_FRONTEND_DIR) && npm run build"

# Preview frontend production build
portal-frontend-preview:
	doppler run -- bash -c "cd $(PORTAL_FRONTEND_DIR) && npm run preview"

panel-frontend-install:
	doppler run -- bash -c "cd $(PANEL_FRONTEND_DIR) && npm install"

panel-frontend-dev:
	doppler run -- bash -c "cd $(PANEL_FRONTEND_DIR) && npm run dev"

panel-frontend-build:
	doppler run -- bash -c "cd $(PANEL_FRONTEND_DIR) && npm run build"

panel-frontend-preview:
	doppler run -- bash -c "cd $(PANEL_FRONTEND_DIR) && npm run preview"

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

# Run email service
portal-backend-email-service:
	cd $(BACKEND_DIR) && \
	go mod tidy && \
	go build -o bin/email-service . && doppler run -- bash -c "go run . email-service"

# Run evaluation service
portal-backend-evaluation-service:
	cd $(BACKEND_DIR) && \
	go mod tidy && \
	go build -o bin/evaluation-service . && doppler run -- bash -c "go run . evaluation-service"

# Generate Swagger docs
portal-backend-swagger:
	cd $(BACKEND_DIR) && swag init --parseDependency --parseInternal --generalInfo main.go --output docs

agent-install:
	cd $(AGENT_DIR) && \
	find . -type d -name "__pycache__" -exec rm -r {} + 2>/dev/null || true && \
	find . -type f -name "*.pyc" -delete 2>/dev/null || true && \
	find . -type f -name "*.pyo" -delete 2>/dev/null || true && \
	find . -type d -name "*.egg-info" -exec rm -r {} + 2>/dev/null || true && \
	find . -type d -name ".pytest_cache" -exec rm -r {} + 2>/dev/null || true && \
	find . -type d -name ".mypy_cache" -exec rm -r {} + 2>/dev/null || true && \
	find . -type d -name ".ruff_cache" -exec rm -r {} + 2>/dev/null || true && \
	uv sync

agent-run:
	doppler run -- bash -c "cd $(AGENT_DIR) && uv run python main.py"

agent-run-livekit:
	doppler run -- bash -c "cd $(AGENT_DIR) && uv run python -m agent.run start"

docker-env-dev:
	doppler secrets download --project panel-mvp-backend --config dev_dev-local-livekit_copy --format env --no-file > $(DOCKER_ENV_FILE)
	@if [ -n "$$DOPPLER_TOKEN" ]; then printf '\nDOPPLER_TOKEN=%s\n' "$$DOPPLER_TOKEN" >> $(DOCKER_ENV_FILE); fi

docker-build: docker-env-dev
	docker compose --env-file $(DOCKER_ENV_FILE) up --build
