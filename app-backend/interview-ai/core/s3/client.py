import logging
import os
import json
from dataclasses import dataclass

import boto3
from botocore.config import Config

logger = logging.getLogger(__name__)


@dataclass(frozen=True)
class S3Config:
    region: str
    bucket: str
    endpoint_url: str | None
    force_path_style: bool


def _get_bool_env(name: str, default: bool = False) -> bool:
    val = os.getenv(name)
    if val is None or val == "":
        return default
    return val.strip().lower() in {"1", "true", "yes", "y", "on"}


def load_s3_config() -> S3Config:
    region = os.getenv("AWS_REGION") or os.getenv("AWS_DEFAULT_REGION") or ""
    bucket = os.getenv("AWS_S3_BUCKET") or os.getenv("S3_BUCKET") or ""
    endpoint_url = os.getenv("AWS_ENDPOINT_URL") or None
    force_path_style = _get_bool_env("AWS_S3_FORCE_PATH_STYLE", default=False)

    if not region:
        raise ValueError("Missing AWS region: set AWS_REGION or AWS_DEFAULT_REGION")
    if not bucket:
        raise ValueError("Missing S3 bucket: set AWS_S3_BUCKET or S3_BUCKET")

    return S3Config(
        region=region,
        bucket=bucket,
        endpoint_url=endpoint_url,
        force_path_style=force_path_style,
    )


def create_s3_client(cfg: S3Config):
    s3_config = Config(
        region_name=cfg.region,
        s3={"addressing_style": "path" if cfg.force_path_style else "auto"},
    )
    client = boto3.client("s3", endpoint_url=cfg.endpoint_url, config=s3_config)
    return client


def upload_text_file(s3_client, bucket: str, key: str, text: str) -> None:
    s3_client.put_object(
        Bucket=bucket,
        Key=key,
        Body=text.encode("utf-8"),
        ContentType="text/plain; charset=utf-8",
    )
    logger.info("Uploaded transcript to S3", extra={"key": key})


def upload_json_file(s3_client, bucket: str, key: str, payload: dict) -> None:
    body = json.dumps(payload, ensure_ascii=False).encode("utf-8")
    s3_client.put_object(
        Bucket=bucket,
        Key=key,
        Body=body,
        ContentType="application/json; charset=utf-8",
    )
    logger.info("Uploaded transcript JSON to S3", extra={"key": key})
