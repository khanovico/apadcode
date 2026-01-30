# syntax=docker/dockerfile:1.6
FROM node:20-bookworm-slim

WORKDIR /app
RUN apt-get update && apt-get install -y --no-install-recommends curl ca-certificates && \
    curl -Ls https://cli.doppler.com/install.sh | sh && \
    apt-get purge -y --auto-remove curl && \
    rm -rf /var/lib/apt/lists/*

COPY portal-frontend/package.json portal-frontend/package-lock.json ./
RUN --mount=type=cache,target=/root/.npm \
    npm ci

COPY portal-frontend ./

EXPOSE 5173
CMD ["doppler","run","--","npm","run","dev","--","--host","0.0.0.0","--port","5173"]
