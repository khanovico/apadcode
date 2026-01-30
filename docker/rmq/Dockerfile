# syntax=docker/dockerfile:1.6
FROM rabbitmq:3.13-management

USER root
RUN apt-get update && apt-get install -y --no-install-recommends ca-certificates curl && \
    curl -Ls https://cli.doppler.com/install.sh | sh && \
    apt-get purge -y --auto-remove curl && \
    rm -rf /var/lib/apt/lists/*

USER rabbitmq
ENTRYPOINT ["/usr/local/bin/doppler","run","--"]
