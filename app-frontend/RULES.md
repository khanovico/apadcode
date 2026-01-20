# Frontend Rules

- Design must support light and dark themes via CSS variables; avoid hardcoded colors. Prefer using theme tokens and `theme-light` / `theme-dark` classes on `body`.
- Keep UI compact and clean; avoid heavy chrome. Use consistent spacing scale and rounded corners.
- Components should be modular and reusable (e.g., shared buttons, inputs, cards). Avoid mixing layout and business logic in the same file.
- New pages/components must import shared styles instead of redefining theme variables.
