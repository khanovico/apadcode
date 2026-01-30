# syntax=docker/dockerfile:1.6
FROM node:20-bookworm-slim

WORKDIR /app
RUN apt-get update && apt-get install -y --no-install-recommends curl ca-certificates gpg gpgv dirmngr && \
    ln -sf /usr/bin/gpg /usr/local/bin/gpg && \
    ln -sf /usr/bin/gpg /usr/local/bin/gpg2 && \
    curl -Ls https://cli.doppler.com/install.sh | sh && \
    apt-get purge -y --auto-remove curl && \
    rm -rf /var/lib/apt/lists/*

COPY panel-frontend/package.json panel-frontend/package-lock.json ./
RUN --mount=type=cache,target=/root/.npm \
    npm ci

COPY panel-frontend ./

CMD ["doppler","run","--","sh","-c","npm run build && npm run preview -- --host 0.0.0.0 --port ${PANEL_FRONTEND_PORT:-5174}"]
