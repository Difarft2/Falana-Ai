# ADR 0002 — Dashboard Template Integration

- Status: Accepted
- Date: 2026-12-29

## Context

FALA needs a reusable Vue 3 admin foundation with Tailwind CSS 4, theming, navigation,
forms, tables, dialogs, and accessible primitives. TailAdmin provides an MIT-licensed Vue
free template, but it includes demo business screens, fake data, npm scripts, and a
`package-lock.json`.

## Decision

- Integrate the upstream TailAdmin Vue template
  (`https://github.com/TailAdmin/vue-tailwind-admin-dashboard`) by copying source into
  `apps/dashboard` without `.git` metadata or submodules.
- Upstream inspected: commit `a1a5d44d5bf2ff2f3a97b93a44d28882e29547ce`, package version
  `2.5.1` on `main` (no tagged GitHub releases were present).
- Preserve `apps/dashboard/LICENSE` (MIT, Copyright 2026 TailAdmin) and attribution in
  `apps/dashboard/README.md` and documentation.
- Keep reusable UI primitives, layouts, navigation/sidebar, theme system, composables,
  icons, forms, tables, dialogs, and shared wrappers.
- Remove demo pages, fake business data, and unused example assets. Keep an empty
  notification list and neutral workspace header instead of fictional users/notifications.
- Replace TailAdmin branding with FALA logos/metadata while keeping attribution.
- Convert dependency management to pnpm; remove `package-lock.json` and produce the
  workspace-root `pnpm-lock.yaml`.
- Remove dependencies verified as unused after demo-page removal (charting, calendar,
  maps, date picker, Sass, unused Tailwind plugins, etc.).

## Consequences

- FALA gets a rich reusable UI foundation without demo clutter.
- Some demo-only reusable compositions were removed with their screen folders; the
  underlying `src/components/ui/**` primitives remain available.
- Upstream template updates will require manual review when syncing UI primitives.
- Version constraints from the template (e.g. Vite 6 / TypeScript 5.7) are retained for
  compatibility and documented in `docs/development/dashboard.md`.
