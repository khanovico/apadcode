.PHONY: portal-frontend-dev portal-frontend-build portal-frontend-install portal-frontend-preview
.PHONY: portal-backend-dev portal-backend-build portal-backend-test portal-backend-install portal-backend-run portal-backend-swagger portal-backend-email-service
.PHONY: portal-backend-evaluation-service portal-backend-email-service agent-install agent-run agent-run-livekit agentv2-run
.PHONY: check-doppler-token docker-env-backend docker-env-frontend docker-env-all
.PHONY: docker-build-backend docker-build-frontend docker-build-all
.PHONY: docker-build-portal-backend docker-build-email-service docker-build-evaluation-service docker-build-interview-ai
.PHONY: docker-build-portal-frontend docker-build-panel-frontend
.PHONY: docker-run-portal-backend docker-run-email-service docker-run-evaluation-service docker-run-interview-ai
.PHONY: docker-run-portal-frontend docker-run-panel-frontend

PORTAL_FRONTEND_DIR := portal-frontend
PANEL_FRONTEND_DIR := panel-frontend
BACKEND_DIR := app-backend/portal-backend
AGENT_DIR := app-backend/interview-ai
DOPPLER_BACKEND_PROJECT := panel-mvp-backend
DOPPLER_BACKEND_CONFIG := dev_dev-local-livekit_copy
DOPPLER_FRONTEND_PROJECT := panel-mvp-frontend
DOPPLER_FRONTEND_CONFIG := dev_local
DOCKER_ENV_BACKEND := .env.backend.docker
DOCKER_ENV_FRONTEND := .env.frontend.docker
UNAME_S := $(shell uname -s)
DOCKER_BUILD_NETWORK ?= $(if $(filter Linux,$(UNAME_S)),host,default)
DOCKER_BUILD_FLAGS ?= --network=$(DOCKER_BUILD_NETWORK)
DOCKER_RUN_NETWORK_BACKEND ?= apad-network
DOCKER_RUN_NETWORK_FRONTEND ?= bridge
DOCKER_RUN_DNS ?= 1.1.1.1 8.8.8.8
DOCKER_RUN_DNS_FLAGS := $(foreach dns,$(DOCKER_RUN_DNS),--dns=$(dns))
DOCKER_RUN_FLAGS_BACKEND ?= $(if $(filter host,$(DOCKER_RUN_NETWORK_BACKEND)),--network=host,--network=$(DOCKER_RUN_NETWORK_BACKEND) $(DOCKER_RUN_DNS_FLAGS))
DOCKER_RUN_FLAGS_FRONTEND ?= $(if $(filter host,$(DOCKER_RUN_NETWORK_FRONTEND)),--network=host,--network=$(DOCKER_RUN_NETWORK_FRONTEND) $(DOCKER_RUN_DNS_FLAGS))
FRONTEND_BUILD_ENV_FILE ?= $(DOCKER_ENV_FRONTEND)
FRONTEND_BUILD_ARG_KEYS := PANEL_BACKEND_URL VITE_API_BASE_URL VITE_PORTAL_BACKEND_URL VITE_PANEL_BACKEND_URL
FRONTEND_BUILD_ARGS = $(shell if [ -f "$(FRONTEND_BUILD_ENV_FILE)" ]; then \
  for key in $(FRONTEND_BUILD_ARG_KEYS); do \
    val=$$(grep -m1 "^$$key=" "$(FRONTEND_BUILD_ENV_FILE)" | sed "s/^$$key=//"); \
    if [ -n "$$val" ]; then printf -- "--build-arg %s=%s " "$$key" "$$val"; fi; \
  done; \
fi)

# Install frontend dependencies
portal-frontend-install:
	doppler run --project $(DOPPLER_FRONTEND_PROJECT) --config $(DOPPLER_FRONTEND_CONFIG) -- bash -c "cd $(PORTAL_FRONTEND_DIR) && npm install"

# Run frontend development server
portal-frontend-dev:
	doppler run --project $(DOPPLER_FRONTEND_PROJECT) --config $(DOPPLER_FRONTEND_CONFIG) -- bash -c "cd $(PORTAL_FRONTEND_DIR) && npm run dev"

# Build frontend for production
portal-frontend-build:
	doppler run --project $(DOPPLER_FRONTEND_PROJECT) --config $(DOPPLER_FRONTEND_CONFIG) -- bash -c "cd $(PORTAL_FRONTEND_DIR) && npm run build"

# Preview frontend production build
portal-frontend-preview:
	doppler run --project $(DOPPLER_FRONTEND_PROJECT) --config $(DOPPLER_FRONTEND_CONFIG) -- bash -c "cd $(PORTAL_FRONTEND_DIR) && npm run preview"

panel-frontend-install:
	doppler run --project $(DOPPLER_FRONTEND_PROJECT) --config $(DOPPLER_FRONTEND_CONFIG) -- bash -c "cd $(PANEL_FRONTEND_DIR) && npm install"

panel-frontend-dev:
	doppler run --project $(DOPPLER_FRONTEND_PROJECT) --config $(DOPPLER_FRONTEND_CONFIG) -- bash -c "cd $(PANEL_FRONTEND_DIR) && npm run dev"

panel-frontend-build:
	doppler run --project $(DOPPLER_FRONTEND_PROJECT) --config $(DOPPLER_FRONTEND_CONFIG) -- bash -c "cd $(PANEL_FRONTEND_DIR) && npm run build"

panel-frontend-preview:
	doppler run --project $(DOPPLER_FRONTEND_PROJECT) --config $(DOPPLER_FRONTEND_CONFIG) -- bash -c "cd $(PANEL_FRONTEND_DIR) && npm run preview"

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
	doppler run --project $(DOPPLER_BACKEND_PROJECT) --config $(DOPPLER_BACKEND_CONFIG) -- bash -c "cd $(BACKEND_DIR) && go run ."

# Run backend server
portal-backend-run:
	cd $(BACKEND_DIR) && \
	swag init --parseDependency --parseInternal --generalInfo main.go --output docs && \
	go mod tidy && \
	go build -o bin/portal-backend . && doppler run --project $(DOPPLER_BACKEND_PROJECT) --config $(DOPPLER_BACKEND_CONFIG) -- bash -c "go run ."

# Run email service
portal-backend-email-service:
	cd $(BACKEND_DIR) && \
	go mod tidy && \
	go build -o bin/email-service . && doppler run --project $(DOPPLER_BACKEND_PROJECT) --config $(DOPPLER_BACKEND_CONFIG) -- bash -c "go run . email-service"

# Run evaluation service
portal-backend-evaluation-service:
	cd $(BACKEND_DIR) && \
	go mod tidy && \
	go build -o bin/evaluation-service . && doppler run --project $(DOPPLER_BACKEND_PROJECT) --config $(DOPPLER_BACKEND_CONFIG) -- bash -c "go run . evaluation-service"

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
	doppler run --project $(DOPPLER_BACKEND_PROJECT) --config $(DOPPLER_BACKEND_CONFIG) -- bash -c "cd $(AGENT_DIR) && uv run python main.py"

agent-run-livekit:
	doppler run -- bash -c "cd $(AGENT_DIR) && uv run python -m agent.run start"

agentv2-run:
	doppler run --project $(DOPPLER_BACKEND_PROJECT) --config $(DOPPLER_BACKEND_CONFIG) -- bash -c "cd $(AGENT_DIR) && uv run python -m run_agentv2 start"

check-doppler-token:
	@if [ -z "$$DOPPLER_TOKEN" ]; then echo "DOPPLER_TOKEN is required. Export it or run: DOPPLER_TOKEN=... make <target>"; exit 1; fi

docker-env-backend: check-doppler-token
	doppler secrets download --project $(DOPPLER_BACKEND_PROJECT) --config $(DOPPLER_BACKEND_CONFIG) --format env --no-file > $(DOCKER_ENV_BACKEND)
	@sed -i -E 's/^([A-Z0-9_]+)="(.*)"$$/\1=\2/' $(DOCKER_ENV_BACKEND)
	@sed -i -E "s/^([A-Z0-9_]+)='(.*)'$$/\\1=\\2/" $(DOCKER_ENV_BACKEND)
	@printf '\nDOPPLER_PROJECT=%s\nDOPPLER_CONFIG=%s\nDOPPLER_TOKEN=%s\n' $(DOPPLER_BACKEND_PROJECT) $(DOPPLER_BACKEND_CONFIG) "$$DOPPLER_TOKEN" >> $(DOCKER_ENV_BACKEND)

docker-env-frontend: check-doppler-token
	doppler secrets download --project $(DOPPLER_FRONTEND_PROJECT) --config $(DOPPLER_FRONTEND_CONFIG) --format env --no-file > $(DOCKER_ENV_FRONTEND)
	@sed -i -E 's/^([A-Z0-9_]+)="(.*)"$$/\1=\2/' $(DOCKER_ENV_FRONTEND)
	@sed -i -E "s/^([A-Z0-9_]+)='(.*)'$$/\\1=\\2/" $(DOCKER_ENV_FRONTEND)
	@printf '\nDOPPLER_PROJECT=%s\nDOPPLER_CONFIG=%s\nDOPPLER_TOKEN=%s\n' $(DOPPLER_FRONTEND_PROJECT) $(DOPPLER_FRONTEND_CONFIG) "$$DOPPLER_TOKEN" >> $(DOCKER_ENV_FRONTEND)

docker-env-all: docker-env-backend docker-env-frontend

docker-build-portal-backend:
	docker build $(DOCKER_BUILD_FLAGS) -f app-backend/portal-backend/Dockerfile.portal-backend -t apad/portal-backend .

docker-build-email-service:
	docker build $(DOCKER_BUILD_FLAGS) -f app-backend/portal-backend/Dockerfile.email-service -t apad/email-service .

docker-build-evaluation-service:
	docker build $(DOCKER_BUILD_FLAGS) -f app-backend/portal-backend/Dockerfile.evaluation-service -t apad/evaluation-service .

docker-build-interview-ai:
	docker build $(DOCKER_BUILD_FLAGS) -f app-backend/interview-ai/Dockerfile -t apad/interview-ai .

docker-build-portal-frontend:
	docker build $(DOCKER_BUILD_FLAGS) $(FRONTEND_BUILD_ARGS) -f portal-frontend/Dockerfile -t apad/portal-frontend .

docker-build-panel-frontend:
	docker build $(DOCKER_BUILD_FLAGS) $(FRONTEND_BUILD_ARGS) -f panel-frontend/Dockerfile -t apad/panel-frontend .

docker-build-backend: docker-build-portal-backend docker-build-email-service docker-build-evaluation-service docker-build-interview-ai

docker-build-frontend: docker-build-portal-frontend docker-build-panel-frontend

docker-build-all: docker-build-backend docker-build-frontend

docker-run-portal-backend: check-doppler-token
	@if [ ! -f $(DOCKER_ENV_BACKEND) ]; then echo "$(DOCKER_ENV_BACKEND) not found. Run: make docker-env-backend"; exit 1; fi
	@port=$$(grep -m1 '^PANEL_BACKEND_PORT=' $(DOCKER_ENV_BACKEND) | sed 's/^PANEL_BACKEND_PORT=//'); \
	docker rm -f apad-portal-backend >/dev/null 2>&1 || true; \
	docker run -d $(DOCKER_RUN_FLAGS_BACKEND) --restart unless-stopped --name apad-portal-backend -p 127.0.0.1:$${port:-8080}:$${port:-8080} \
		--env-file $(DOCKER_ENV_BACKEND) \
		apad/portal-backend

docker-run-email-service: check-doppler-token
	@if [ ! -f $(DOCKER_ENV_BACKEND) ]; then echo "$(DOCKER_ENV_BACKEND) not found. Run: make docker-env-backend"; exit 1; fi
	@docker rm -f apad-email-service >/dev/null 2>&1 || true; \
	docker run -d $(DOCKER_RUN_FLAGS_BACKEND) --restart unless-stopped --name apad-email-service \
		--env-file $(DOCKER_ENV_BACKEND) \
		apad/email-service

docker-run-evaluation-service: check-doppler-token
	@if [ ! -f $(DOCKER_ENV_BACKEND) ]; then echo "$(DOCKER_ENV_BACKEND) not found. Run: make docker-env-backend"; exit 1; fi
	@docker rm -f apad-evaluation-service >/dev/null 2>&1 || true; \
	docker run -d $(DOCKER_RUN_FLAGS_BACKEND) --restart unless-stopped --name apad-evaluation-service \
		--env-file $(DOCKER_ENV_BACKEND) \
		apad/evaluation-service

docker-run-interview-ai: check-doppler-token
	@if [ ! -f $(DOCKER_ENV_BACKEND) ]; then echo "$(DOCKER_ENV_BACKEND) not found. Run: make docker-env-backend"; exit 1; fi
	@docker rm -f apad-interview-ai >/dev/null 2>&1 || true; \
	docker run -d $(DOCKER_RUN_FLAGS_BACKEND) --restart unless-stopped --name apad-interview-ai \
		--env-file $(DOCKER_ENV_BACKEND) \
		apad/interview-ai uv run python -m run_agentv2 start

docker-run-portal-frontend: check-doppler-token
	@if [ ! -f $(DOCKER_ENV_FRONTEND) ]; then echo "$(DOCKER_ENV_FRONTEND) not found. Run: make docker-env-frontend"; exit 1; fi
	@port=$$(grep -m1 '^PORTAL_FRONTEND_PORT=' $(DOCKER_ENV_FRONTEND) | sed 's/^PORTAL_FRONTEND_PORT=//'); \
	docker rm -f apad-portal-frontend >/dev/null 2>&1 || true; \
	docker run -d $(DOCKER_RUN_FLAGS_FRONTEND) --restart unless-stopped --name apad-portal-frontend -p 127.0.0.1:$${port:-5173}:80 \
		--env-file $(DOCKER_ENV_FRONTEND) \
		apad/portal-frontend

docker-run-panel-frontend: check-doppler-token
	@if [ ! -f $(DOCKER_ENV_FRONTEND) ]; then echo "$(DOCKER_ENV_FRONTEND) not found. Run: make docker-env-frontend"; exit 1; fi
	@port=$$(grep -m1 '^PANEL_FRONTEND_PORT=' $(DOCKER_ENV_FRONTEND) | sed 's/^PANEL_FRONTEND_PORT=//'); \
	docker rm -f apad-panel-frontend >/dev/null 2>&1 || true; \
	docker run -d $(DOCKER_RUN_FLAGS_FRONTEND) --restart unless-stopped --name apad-panel-frontend -p 127.0.0.1:$${port:-5174}:80 \
		--env-file $(DOCKER_ENV_FRONTEND) \
		apad/panel-frontend

docker-run-all: docker-run-portal-backend docker-run-email-service docker-run-evaluation-service docker-run-interview-ai docker-run-portal-frontend docker-run-panel-frontend
docker-run-frontend: docker-run-portal-frontend docker-run-panel-frontend
docker-run-backend: docker-run-portal-backend docker-run-email-service docker-run-evaluation-service