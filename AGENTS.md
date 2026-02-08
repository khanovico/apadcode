# Agent Instructions

- Always read and follow `app-backend/portal-backend/RULES.md` before making backend changes. Workspace isolation is mandatory: every request/job must carry a verified `workspaceId`, all data access must enforce `{workspaceId}` scoping, aggregation pipelines must start with `$match {workspaceId}`, and caches/storage must be namespaced.
- Reject or fix changes that trust client-provided workspace IDs, omit workspace scoping, or allow cross-tenant data exposure.
- For portal frontend changes, read `portal-frontend/RULES.md`. Maintain compact, clean UI with light/dark themes via shared CSS variables; avoid hardcoded colors and keep components modular/reusable. Make sure everything is strongly typed and safe!
- for Interview-ai codebase, read `rules.md` inside `interivew-ai` folder.