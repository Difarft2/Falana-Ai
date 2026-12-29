# Dashboard Template Integration

## Attribution

- Upstream project: [TailAdmin Vue Free](https://github.com/TailAdmin/vue-tailwind-admin-dashboard)
- Inspected upstream commit: `a1a5d44d5bf2ff2f3a97b93a44d28882e29547ce` (`main`, 2026-12-23)
- Upstream `package.json` version: `2.5.1`
- No GitHub tags or releases were published at inspection time, so `main` was used as the
  latest stable source.
- License: MIT — original copyright and permission notice preserved verbatim in
  `apps/dashboard/LICENSE`.

FALA branding (logos, favicon, metadata, neutral workspace/header copy) replaces TailAdmin
branding. Attribution remains in the license, package README, error page footer, and docs.

## Retained from upstream

- All reusable UI primitives in `src/components/ui/**`:
  - alert, avatar, badge, button, button-group, card, checkbox, collapsible, combobox,
    dialog, dropdown-menu, field, file-input, input, input-group, label, pagination,
    radio-group, scroll-area, select, sidebar, switch, table, textarea, video.
- Shared wrappers in `src/components/common/**`: `ComponentCard`, `PageBreadcrumb`,
  `CommonGridShape`.
- Layout and navigation: `AdminLayout`, `AuthLayout`, sidebar/header components, sidebar
  provider, theme provider, theme toggler, notification dropdown, user dropdown.
- Theme system: Tailwind CSS 4 design tokens in `src/assets/main.css`, `useTheme`, RTL
  support (`useRTL`), `cn` utility, focus helper, form validation helper, view model helper.
- Icon library in `src/icons/layout/**` (reusable set, kept even where not used yet).
- Reusable full-width page pieces: 404 error component, auth theme toggler, divider.
- Complex reusable layout behaviors: collapsible/sidebar interactions, dropdowns, dialogs,
  selects, comboboxes, accessible Reka UI wrappers.

## Removed from upstream

- Demo pages/views: eCommerce dashboard, calendar, profile, form elements showcase, basic
  tables showcase, chart pages, UI element showcase pages, blank page, auth sign-in/sign-up
  pages.
- Demo-only composition folders: `src/components/main/**` (ecommerce, calendar, demo
  forms/tables/profile/blank page) and `src/components/others/**` (demo charts and
  UI-element examples).
- Fake business/personal data: orders, metrics, customers, products, events, notifications,
  user identity, auth demo schemas/forms.
- Demo assets: brand logos, card/product/user/task/carousel/chat/country/flag collections,
  grid image samples, video thumbnails, extra error illustrations (kept 404 only), and
  TailAdmin logo files (replaced with FALA assets).
- Upstream repository metadata: nested `.git`, `package-lock.json`, upstream `AGENTS.md`,
  upstream README/banner, upstream VS Code settings, duplicate editor/git config files.

## Dependency cleanup

Removed after verifying imports/references:

- `@fullcalendar/vue3`, `fullcalendar` (calendar demo only)
- `apexcharts`, `vue3-apexcharts` (chart demos/dashboard only)
- `jsvectormap` (demographic map demo only)
- `flatpickr` (demo date/time inputs only)
- `temporal-polyfill` (no imports)
- `@tailwindcss/forms`, `@tailwindcss/typography` (not loaded or referenced; their overrides
  entry removed)
- `sass-embedded` (no Sass sources/imports)

Also removed CSS sections for those third-party libraries from `src/assets/main.css`.

## Version constraints and rationale

- **Vite 6** (`^6.4.3`, resolved `6.4.6`) and matching `@vitejs/plugin-vue` 5.x are retained
  because the upstream template is built on Vite 6; blindly moving to Vite 8 would require
  upgrading the Vue plugin and template config together.
- **TypeScript ~5.7.3** and `vue-tsc ^3.4.4` are retained to match the upstream template's
  type-check toolchain. TypeScript 7.x is latest globally but not verified with this
  template.
- **vue-router ^4.6.4** (resolved 4.6.5) is retained instead of vue-router 5.
- **tailwind-merge ^2.6.1** is retained to match the template's `cn` helper extension API.
- **ESLint 10.17.0 / eslint-plugin-vue 10.14.0** were upgraded from the template's
  deprecated ESLint 9 version because the Vue ESLint configs support ESLint 10. To keep
  `vue-tsc --build` stable, `eslint.config.ts` is excluded from `tsconfig.node.json`
  include list (ESLint still executes it through jiti).
- **Other dependencies** resolve to the latest compatible stable versions within the
  upstream ranges through `pnpm-lock.yaml` (e.g. Vue 3.5.48, Reka UI 2.13.1, Tailwind CSS
  4.3.5).

## Package manager conversion

- Workspace root `pnpm-workspace.yaml` includes `apps/dashboard` and `packages/*`.
- Root `package.json` provides convenience scripts; `apps/dashboard/package.json` can be
  run directly with `pnpm --dir apps/dashboard <script>` or from inside the directory.
- `package-lock.json` and `yarn.lock` are not present. Lockfile lives at repository root:
  `pnpm-lock.yaml`.
- `pnpm-workspace.yaml` explicitly allows the `esbuild` postinstall build script required
  by Vite.

## Current FALA integration

- Routes/views: sign-in, setup PIN, overview, conversations/chat, memories, personality,
  behavior, providers, tasks, and system/audit.
- API client under `src/api/` calls same-origin `/api/v1`; Vite dev server proxies `/api` to
  `http://127.0.0.1:8080`.
- Auth state lives in `src/stores/auth.ts`; the router guard redirects unauthenticated users
  to setup or sign-in while the backend session cookie remains HttpOnly.
- Sidebar navigation covers the implemented FALA views.

## Current limitations

- Notifications dropdown remains template UI without a backend data source.
- The language selector in the header only toggles RTL/LTR direction for template testing;
  it is not a complete localization system.
