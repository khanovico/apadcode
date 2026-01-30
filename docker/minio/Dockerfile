# syntax=docker/dockerfile:1.6
FROM busybox:1.36.1 AS busybox

FROM debian:bookworm-slim AS doppler
RUN apt-get update && apt-get install -y --no-install-recommends ca-certificates curl && \
    curl -Ls https://cli.doppler.com/install.sh | sh && \
    rm -rf /var/lib/apt/lists/*

FROM minio/minio:latest

COPY --from=busybox /bin/busybox /bin/sh
COPY --from=doppler /usr/local/bin/doppler /usr/local/bin/doppler
COPY --from=doppler /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/ca-certificates.crt
COPY --chmod=755 docker/minio/entrypoint.sh /usr/local/bin/minio-entrypoint.sh

ENTRYPOINT ["/usr/local/bin/doppler","run","--","/usr/local/bin/minio-entrypoint.sh"]
CMD ["server","/data","--console-address",":9001"]
