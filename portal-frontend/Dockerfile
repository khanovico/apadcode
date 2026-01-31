# syntax=docker/dockerfile:1.6
FROM node:20-bookworm-slim AS build

WORKDIR /app

COPY portal-frontend/package.json portal-frontend/package-lock.json ./
RUN --mount=type=cache,target=/root/.npm \
    npm ci

COPY portal-frontend ./

ARG PANEL_BACKEND_URL
ARG VITE_API_BASE_URL
ARG VITE_PORTAL_BACKEND_URL
ARG VITE_PANEL_BACKEND_URL
ENV PANEL_BACKEND_URL=${PANEL_BACKEND_URL}
ENV VITE_API_BASE_URL=${VITE_API_BASE_URL}
ENV VITE_PORTAL_BACKEND_URL=${VITE_PORTAL_BACKEND_URL}
ENV VITE_PANEL_BACKEND_URL=${VITE_PANEL_BACKEND_URL}

RUN npm run build

FROM nginx:1.27-alpine

COPY portal-frontend/nginx.conf /etc/nginx/conf.d/default.conf
COPY --from=build /app/dist /usr/share/nginx/html

EXPOSE 80
