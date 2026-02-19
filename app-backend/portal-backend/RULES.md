# Portal Backend Rules

## Workspace Isolation (must follow)
- Every request, job, and event must carry a trusted `workspaceId` (from auth/session, not client input alone) that is verified for membership before use.
- All data access (queries, aggregations, updates, deletes) must be routed through repository/helper functions that automatically inject `{workspaceId: <ctx.workspaceId>}`; direct driver calls without scoping are prohibited.
- Aggregation pipelines must begin with `$match: {workspaceId: <ctx.workspaceId>}` and any `$lookup` must also be constrained by the same `workspaceId`.
- Collections must enforce compound indexes including `workspaceId` for uniqueness and performance (e.g., `{workspaceId: 1, slug: 1}` unique).
- No shared caches or storage keys without a workspace namespace (e.g., `workspace:{id}:...`).
- Code review checklist: reject changes that omit workspace scoping, trust client-provided workspace IDs, or allow cross-tenant data exposure.

## API Documentation
- Any new or updated API must be annotated for Swagger (handler comments, request/response models) and the generated docs must stay in sync (run `make portal-backend-swagger` / `swag init`). Reject changes that ship endpoints without Swagger coverage or with stale docs.
- This documentation is done automatically during backend building process. So you don't need to manually touch the swagger api docs. So this is just for you to have understanding about the current flow of my backend API documentization method.
