# syntax=docker/dockerfile:1.6
FROM node:20-bookworm-slim

WORKDIR /app

COPY portal-frontend/package.json portal-frontend/package-lock.json ./
RUN --mount=type=cache,target=/root/.npm \
    npm ci

COPY portal-frontend ./

CMD ["sh","-c","npm run build && npm run preview -- --host 0.0.0.0 --port ${PORTAL_FRONTEND_PORT:-5173}"]
