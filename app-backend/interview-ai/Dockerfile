# syntax=docker/dockerfile:1.6
FROM python:3.12-slim

WORKDIR /app
ENV PYTHONDONTWRITEBYTECODE=1 \
    PYTHONUNBUFFERED=1

RUN apt-get update && apt-get install -y --no-install-recommends curl ca-certificates gpg gpgv dirmngr && \
    ln -sf /usr/bin/gpg /usr/local/bin/gpg && \
    ln -sf /usr/bin/gpg /usr/local/bin/gpg2 && \
    curl -Ls https://cli.doppler.com/install.sh | sh && \
    pip install --no-cache-dir uv && \
    rm -rf /var/lib/apt/lists/*

COPY app-backend/interview-ai/pyproject.toml app-backend/interview-ai/uv.lock ./
RUN --mount=type=cache,target=/root/.cache/uv \
    uv sync --frozen --no-install-project

COPY app-backend/interview-ai ./

CMD ["doppler","run","--","uv","run","python","-m","agent.run","start"]
