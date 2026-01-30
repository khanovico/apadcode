.PHONY: portal-frontend-dev portal-frontend-build portal-frontend-install portal-frontend-preview
.PHONY: portal-backend-dev portal-backend-build portal-backend-test portal-backend-install portal-backend-run portal-backend-swagger portal-backend-email-service
.PHONY: portal-backend-evaluation-service portal-backend-email-service agent-install agent-run agent-run-livekit
.PHONY: check-doppler-token docker-build-backend docker-build-frontend docker-build-all
.PHONY: docker-build-portal-backend docker-build-email-service docker-build-evaluation-service docker-build-interview-ai
.PHONY: docker-build-portal-frontend docker-build-panel-frontend
.PHONY: docker-run-portal-backend docker-run-email-service docker-run-evaluation-service docker-run-interview-ai
.PHONY: docker-run-portal-frontend docker-run-panel-frontend

PORTAL_FRONTEND_DIR := portal-frontend
PANEL_FRONTEND_DIR := panel-frontend
BACKEND_DIR := app-backend/portal-backend
AGENT_DIR := app-backend/interview-ai
DOPPLER_BACKEND_PROJECT := panel-mvp-backend
DOPPLER_BACKEND_CONFIG := dev_dev-cloud-livekit
DOPPLER_FRONTEND_PROJECT := panel-mvp-frontend
DOPPLER_FRONTEND_CONFIG := dev_local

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

check-doppler-token:
	@if [ -z "$$DOPPLER_TOKEN" ]; then echo "DOPPLER_TOKEN is required. Export it or run: DOPPLER_TOKEN=... make <target>"; exit 1; fi

docker-build-portal-backend:
	docker build -f app-backend/portal-backend/Dockerfile.portal-backend -t apad/portal-backend .

docker-build-email-service:
	docker build -f app-backend/portal-backend/Dockerfile.email-service -t apad/email-service .

docker-build-evaluation-service:
	docker build -f app-backend/portal-backend/Dockerfile.evaluation-service -t apad/evaluation-service .

docker-build-interview-ai:
	docker build -f app-backend/interview-ai/Dockerfile -t apad/interview-ai .

docker-build-portal-frontend:
	docker build -f portal-frontend/Dockerfile -t apad/portal-frontend .

docker-build-panel-frontend:
	docker build -f panel-frontend/Dockerfile -t apad/panel-frontend .

docker-build-backend: docker-build-portal-backend docker-build-email-service docker-build-evaluation-service docker-build-interview-ai

docker-build-frontend: docker-build-portal-frontend docker-build-panel-frontend

docker-build-all: docker-build-backend docker-build-frontend

docker-run-portal-backend: check-doppler-token
	doppler run --project $(DOPPLER_BACKEND_PROJECT) --config $(DOPPLER_BACKEND_CONFIG) -- sh -c '\
		port=$${PORTAL_BACKEND_PORT:-8080}; \
		docker rm -f apad-portal-backend >/dev/null 2>&1 || true; \
		docker run -d --restart unless-stopped --name apad-portal-backend -p $$port:$$port \
			-e DOPPLER_PROJECT=$(DOPPLER_BACKEND_PROJECT) \
			-e DOPPLER_CONFIG=$(DOPPLER_BACKEND_CONFIG) \
			-e DOPPLER_TOKEN=$$DOPPLER_TOKEN \
			apad/portal-backend; \
	'

docker-run-email-service: check-doppler-token
	doppler run --project $(DOPPLER_BACKEND_PROJECT) --config $(DOPPLER_BACKEND_CONFIG) -- sh -c '\
		docker rm -f apad-email-service >/dev/null 2>&1 || true; \
		docker run -d --restart unless-stopped --name apad-email-service \
			-e DOPPLER_PROJECT=$(DOPPLER_BACKEND_PROJECT) \
			-e DOPPLER_CONFIG=$(DOPPLER_BACKEND_CONFIG) \
			-e DOPPLER_TOKEN=$$DOPPLER_TOKEN \
			apad/email-service; \
	'

docker-run-evaluation-service: check-doppler-token
	doppler run --project $(DOPPLER_BACKEND_PROJECT) --config $(DOPPLER_BACKEND_CONFIG) -- sh -c '\
		docker rm -f apad-evaluation-service >/dev/null 2>&1 || true; \
		docker run -d --restart unless-stopped --name apad-evaluation-service \
			-e DOPPLER_PROJECT=$(DOPPLER_BACKEND_PROJECT) \
			-e DOPPLER_CONFIG=$(DOPPLER_BACKEND_CONFIG) \
			-e DOPPLER_TOKEN=$$DOPPLER_TOKEN \
			apad/evaluation-service; \
	'

docker-run-interview-ai: check-doppler-token
	doppler run --project $(DOPPLER_BACKEND_PROJECT) --config $(DOPPLER_BACKEND_CONFIG) -- sh -c '\
		docker rm -f apad-interview-ai >/dev/null 2>&1 || true; \
		docker run -d --restart unless-stopped --name apad-interview-ai \
			-e DOPPLER_PROJECT=$(DOPPLER_BACKEND_PROJECT) \
			-e DOPPLER_CONFIG=$(DOPPLER_BACKEND_CONFIG) \
			-e DOPPLER_TOKEN=$$DOPPLER_TOKEN \
			apad/interview-ai; \
	'

docker-run-portal-frontend: check-doppler-token
	doppler run --project $(DOPPLER_FRONTEND_PROJECT) --config $(DOPPLER_FRONTEND_CONFIG) -- sh -c '\
		port=$${PORTAL_FRONTEND_PORT:-5173}; \
		docker rm -f apad-portal-frontend >/dev/null 2>&1 || true; \
		docker run -d --restart unless-stopped --name apad-portal-frontend -p $$port:$$port \
			-e DOPPLER_PROJECT=$(DOPPLER_FRONTEND_PROJECT) \
			-e DOPPLER_CONFIG=$(DOPPLER_FRONTEND_CONFIG) \
			-e DOPPLER_TOKEN=$$DOPPLER_TOKEN \
			apad/portal-frontend; \
	'

docker-run-panel-frontend: check-doppler-token
	doppler run --project $(DOPPLER_FRONTEND_PROJECT) --config $(DOPPLER_FRONTEND_CONFIG) -- sh -c '\
		port=$${PANEL_FRONTEND_PORT:-5174}; \
		docker rm -f apad-panel-frontend >/dev/null 2>&1 || true; \
		docker run -d --restart unless-stopped --name apad-panel-frontend -p $$port:$$port \
			-e DOPPLER_PROJECT=$(DOPPLER_FRONTEND_PROJECT) \
			-e DOPPLER_CONFIG=$(DOPPLER_FRONTEND_CONFIG) \
			-e DOPPLER_TOKEN=$$DOPPLER_TOKEN \
			apad/panel-frontend; \
	'
