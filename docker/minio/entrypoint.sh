#!/bin/sh
set -e

if [ -z "${MINIO_ROOT_USER:-}" ] && [ -n "${AWS_ACCESS_KEY_ID:-}" ]; then
  export MINIO_ROOT_USER="${AWS_ACCESS_KEY_ID}"
fi

if [ -z "${MINIO_ROOT_PASSWORD:-}" ] && [ -n "${AWS_SECRET_ACCESS_KEY:-}" ]; then
  export MINIO_ROOT_PASSWORD="${AWS_SECRET_ACCESS_KEY}"
fi

if [ -z "${MINIO_BUCKET:-}" ] && [ -n "${S3_BUCKET:-}" ]; then
  export MINIO_BUCKET="${S3_BUCKET}"
fi

exec minio "$@"
