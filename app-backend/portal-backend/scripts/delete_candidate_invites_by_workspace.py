#!/usr/bin/env python3

import argparse
import os
import sys
from contextlib import suppress

from bson import ObjectId
from pymongo import MongoClient
from pymongo.errors import PyMongoError


def parse_args() -> argparse.Namespace:
    parser = argparse.ArgumentParser(
        description="Delete candidate_invites for a specific workspace (dry-run by default)."
    )
    parser.add_argument(
        "--workspace-id",
        required=True,
        help="Workspace ObjectID (hex string).",
    )
    parser.add_argument(
        "--apply",
        action="store_true",
        help="Apply deletion. Without this flag, script performs dry-run only.",
    )
    parser.add_argument(
        "--mongo-conn-str",
        default=os.getenv("MONGO_CONN_STR", ""),
        help="Mongo connection string. Defaults to MONGO_CONN_STR env var.",
    )
    parser.add_argument(
        "--mongo-db-name",
        default=os.getenv("MONGO_DB_NAME", "portal"),
        help="Mongo database name. Defaults to MONGO_DB_NAME env var or 'portal'.",
    )
    return parser.parse_args()


def main() -> int:
    args = parse_args()

    if not args.mongo_conn_str:
        print("error: missing Mongo connection string (set MONGO_CONN_STR or --mongo-conn-str)", file=sys.stderr)
        return 1

    if not ObjectId.is_valid(args.workspace_id):
        print(f"error: invalid workspace id: {args.workspace_id}", file=sys.stderr)
        return 1

    workspace_id = ObjectId(args.workspace_id)
    client: MongoClient | None = None
    try:
        client = MongoClient(args.mongo_conn_str, serverSelectionTimeoutMS=10_000)
        db = client[args.mongo_db_name]

        workspace_doc = db["workspaces"].find_one({"_id": workspace_id}, {"slug": 1})
        if workspace_doc is None:
            print(f"error: workspace not found: {args.workspace_id}", file=sys.stderr)
            return 1

        candidate_invites = db["candidate_invites"]
        scoped_filter = {"workspaceId": workspace_id}
        count = candidate_invites.count_documents(scoped_filter)

        slug = workspace_doc.get("slug", "")
        print(
            f"workspace={args.workspace_id} slug={slug} candidate_invites={count} apply={args.apply}"
        )

        if not args.apply:
            print("dry-run complete (no deletes). Re-run with --apply to delete candidate_invites.")
            return 0

        result = candidate_invites.delete_many(scoped_filter)
        print(f"deleted candidate_invites workspace={args.workspace_id} deleted={result.deleted_count}")
        return 0
    except PyMongoError as exc:
        print(f"error: mongodb operation failed: {exc}", file=sys.stderr)
        return 1
    finally:
        if client is not None:
            with suppress(Exception):
                client.close()


if __name__ == "__main__":
    raise SystemExit(main())
