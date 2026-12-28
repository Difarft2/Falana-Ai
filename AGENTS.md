# AGENTS.md — Falana AI (FALA)

This file defines project-specific rules for coding agents and contributors working in
this repository. Read it before changing code, dependencies, infrastructure, or docs.

## Project identity

Falana AI (FALA) is a personal AI companion project. The repository currently contains
only the local project foundation: a Go core scaffold, a Python AI runtime scaffold, a
Vue dashboard shell, workspace configuration, and documentation. Do not describe planned
features as implemented.

## Architecture

- The agreed architecture is a **modular monolith**.
- `apps/core` (Go) is the central orchestrator, domain logic owner, persistence boundary,
  and owner of PostgreSQL access.
- `apps/ai-runtime` (Python) hosts the AI runtime and model integration layer. It must not
  connect directly to PostgreSQL; persistence goes through the core with explicit contracts.
- `apps/dashboard` is a Vue 3 + Vite + TypeScript + Tailwind CSS 4 web client.
- `apps/interfaces` is reserved for future platform adapters; do not add code there until a
  concrete adapter requirement exists.
- `packages/contracts` is reserved for shared API and event contracts.
- `packages/shared` is reserved for shared development utilities and types.
- `infrastructure` holds local infrastructure configuration and future deployment config.
- `docs` holds architecture, decisions, development, and security documentation.

### Modular monolith principles

- Keep domain boundaries explicit inside the Go core (future `internal/modules/<module>`).
- Modules own their domain logic, persistence adapters, and application services behind
  interfaces. Do not import another module's internal packages; coordinate through explicit
  application interfaces or shared contracts.
- Platform concerns belong under `apps/core/internal/{config,logging,database,httpapi}`.
- Do not split components into microservices unless a demonstrated requirement justifies
  extraction.
- Do not add Redis, Kafka, Kubernetes, message brokers, service meshes, or similar
  infrastructure without a demonstrated requirement and explicit approval.
- Prefer standard library and minimal dependencies.

## Directory responsibilities

| Path | Responsibility | Notes |
|---|---|---|
| `apps/core` | Go core API and domain foundation | Owns PostgreSQL connectivity and migrations |
| `apps/ai-runtime` | Python FastAPI AI runtime foundation | No AI providers or models yet |
| `apps/dashboard` | Vue 3 dashboard shell | TailAdmin Vue base with reusable UI primitives |
| `apps/interfaces` | Future platform adapters | Documentation only until needed |
| `packages/contracts` | Future API/event contracts | No generated placeholders |
| `packages/shared` | Future shared utilities/types | No generated placeholders |
| `infrastructure` | Local/deployment infrastructure config | No unnecessary containers |
| `docs` | Reviewed public documentation | Never store secrets or private notes |

## Language and tooling conventions

### Go (`apps/core`)

- Use the existing Go 1.27.5 installation. Module path is
  `github.com/Difarft2/Falana-Ai/apps/core`.
- Layout: `cmd/` for binaries, `internal/` for private packages, `migrations/` for SQL.
- Use `log/slog` structured JSON logging and environment-based configuration.
- Keep handlers thin; wire dependencies in `cmd/fala-core/main.go`.
- Use `gofmt`, `go vet ./...`, `go test ./...`, and `go build ./...`.
- Do not add business logic to the foundation without a scoped task.

### Python (`apps/ai-runtime`)

- Use `uv` with the project-local `.venv` and Python 3.14 (`pyproject.toml` +
  `uv.lock`).
- Keep dependencies minimal. Do not install large ML frameworks until a concrete model
  integration requires them.
- Use type hints, Pydantic settings for configuration, and JSON structured logging.
- Run `uv run pytest` and `uv run ruff check .`.
- Never add a PostgreSQL driver or direct database access here.

### Vue / TypeScript (`apps/dashboard`)

- Use Vue 3 Composition API with `<script setup lang="ts">`, Vue Router, and strict
  TypeScript. Do not convert the dashboard to Nuxt.
- Use Tailwind CSS 4 tokens from `src/assets/main.css`. Do not introduce a
  `tailwind.config.js`.
- Follow existing RTL/logical property conventions (`ms-`, `me-`, `ps-`, `pe-`, `start-`,
  `end-`) and include dark mode variants for styled elements.
- Keep reusable primitives under `src/components/ui/`, shared wrappers under
  `src/components/common/`, and layout under `src/components/layout/`. Do not delete
  reusable primitives merely because the current dashboard does not use them yet.
- Preserve the TailAdmin MIT license and attribution in `apps/dashboard/LICENSE`,
  `apps/dashboard/README.md`, and documentation.
- Run `pnpm --dir apps/dashboard type-check`, `lint`, and `build` for dashboard changes.

### JavaScript package management

- Use **pnpm exclusively**. Never use npm or yarn to install dependencies.
- Do not commit `package-lock.json` or `yarn.lock`; the workspace lockfile is
  `pnpm-lock.yaml` at the repository root.
- Add workspace scripts to root `package.json` when useful; keep app-specific scripts in
  `apps/dashboard/package.json`.
- Avoid unnecessary root dependencies and duplicated installations.

## Security requirements

- Never commit real credentials, database passwords, API keys, tokens, private keys, PINs
  or PIN hashes, session material, or personal data. This is a public repository.
- Use ignored `.env` files locally; commit only sanitized `.env.example` templates with
  placeholders. The Go core reads process environment only (load `.env` with
  `set -a; . ./.env; set +a` or export variables), while the Python runtime loads
  `apps/ai-runtime/.env` via `pydantic-settings` when run from that directory.
- Do not print secrets in logs, docs, error messages, or reports. Connection URLs must not
  be logged because they may contain credentials.
- Bind local services to `127.0.0.1` by default.
- Do not modify PostgreSQL system configuration or create another cluster.
- Do not modify GitHub settings or branch protection.
- Do not create CI/CD workflows or deploy anything unless explicitly requested.
- Treat any committed secret as compromised: rotate it immediately; history rewriting is
  not sufficient.

## Database and migration conventions

- PostgreSQL is owned by `apps/core` only. Use the native PostgreSQL 18.x installation;
  do not add another database container or cluster.
- Schema changes must be SQL migration pairs in `apps/core/migrations/` using
  `golang-migrate` naming: `NNNNNN_description.up.sql` and `NNNNNN_description.down.sql`.
- Never edit an applied migration; add a new numbered migration instead.
- Migrations are embedded in the Go binary via `apps/core/migrations/embed.go` and applied
  with `go run ./cmd/fala-migrate` when `FALA_DATABASE_URL` is set.
- The initial baseline migration is intentionally empty; do not add domain tables until
  the corresponding domain task is approved.
- Keep credentials in environment variables and never hard-code them.

## Testing requirements

- Add or update tests for changed behavior. Every Go package change must keep
  `go test ./...` and `go vet ./...` passing. Every Python change must keep
  `uv run pytest` and `uv run ruff check .` passing. Dashboard changes must pass
  `vue-tsc --build`, ESLint, and a production Vite build.
- Prefer fast unit tests with no external services. Do not require a live PostgreSQL
  instance for unit tests; use interfaces/stubs. Document any manual database checks.
- Validate configuration, imports, lockfiles, and `git diff` before reporting completion.

## Git and branch workflow

- Work only on a feature branch. Current flow: `feature/* -> develop -> staging -> main`.
- Do not push directly to `develop`, `staging`, or `main`; use reviewed pull requests.
- Do not create commits automatically. Do not run `git reset --hard` or `git clean`.
- Do not delete unrelated files. Preserve governance files (`SECURITY.md`, `.github/*`)
  unless the task explicitly changes them.
- Keep changes scoped to the task and review the diff for accidental deletions or secrets.

## Decision and safety rules

- Do not introduce unnecessary architectural complexity or speculative services.
- Ask the developer before any destructive operation or major architectural change
  (new service boundary, new infrastructure dependency, schema-destructive migration,
  major framework upgrade, or changing package managers).
- Report unresolved decisions and missing prerequisites instead of guessing.
- Document version constraints and reasons when retaining an older compatible version.
