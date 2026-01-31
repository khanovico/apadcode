# syntax=docker/dockerfile:1.6
FROM node:20-bookworm-slim

WORKDIR /app

COPY panel-frontend/package.json panel-frontend/package-lock.json ./
RUN --mount=type=cache,target=/root/.npm \
    npm ci

COPY panel-frontend ./

CMD ["sh","-c","npm run build && npm run preview -- --host 0.0.0.0 --port ${PANEL_FRONTEND_PORT:-5174}"]
