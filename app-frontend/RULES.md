# Frontend Rules

- Design must support light and dark themes via CSS variables; avoid hardcoded colors. Prefer using theme tokens and `theme-light` / `theme-dark` classes on `body`.
- Keep UI compact and clean; avoid heavy chrome. Use consistent spacing scale and rounded corners.
- Components should be modular and reusable (e.g., shared buttons, inputs, cards). Avoid mixing layout and business logic in the same file.
- New pages/components must import shared styles instead of redefining theme variables.
- Keep imports clean: group by 1) React/third-party, 2) alias imports (`@consts`, `@lib`, `@modules`, `@state`, `@ui`), 3) relative. Order by length of import line, Alphabetize within groups, remove unused, and prefer aliases over deep relative paths.
- Before coding, restate the request as a checklist with “done when” acceptance criteria; verify against it before marking a task done.
- Smoke-test interactions after layout changes (nav routing, collapse/expand, overlays, default active states) and confirm nothing regressed.
- Build reusable components first when a pattern will repeat (tables, drawers, nav items) to avoid one-off fixes.
- Always do a theme and responsiveness pass (light/dark and at least one mobile breakpoint) before calling a UI change complete.
