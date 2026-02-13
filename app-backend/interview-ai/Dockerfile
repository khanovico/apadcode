# syntax=docker/dockerfile:1.6
FROM python:3.12-slim

WORKDIR /app
ENV PYTHONDONTWRITEBYTECODE=1 \
    PYTHONUNBUFFERED=1

RUN apt-get update && apt-get install -y --no-install-recommends ca-certificates && \
    pip install --no-cache-dir uv && \
    rm -rf /var/lib/apt/lists/*

COPY app-backend/interview-ai/pyproject.toml app-backend/interview-ai/uv.lock ./
RUN --mount=type=cache,target=/root/.cache/uv \
    uv sync --frozen --no-install-project

COPY app-backend/interview-ai ./

CMD ["uv","run","python","-m","run_agentv2","start"]
