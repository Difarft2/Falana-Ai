# AGENTS.md — Falana AI (FALA)

Project rules for coding agents and contributors. Read this file before changing code,
dependencies, infrastructure, configuration, or documentation.

## Project identity and current status

Falana AI (FALA) is a personal AI companion: **Friend First, Assistant Second**. The
repository contains an implemented foundation covering Phases 2–8 and hardening work,
not merely empty scaffolding. Do not describe implemented features as planned, and do
not describe unverified live-environment behavior as production-verified.

Current implementation:
- Go Core modular monolith: owner authentication, policy, orchestration, domain modules,
  PostgreSQL persistence adapters/migrations, background task processing, and HTTP APIs.
- Python AI Runtime: provider routing, model integration, personality/behavior context,
  memory-candidate extraction, internal authentication, and structured redacted logging.
- Vue dashboard: owner setup/sign-in and operational views for conversations, memories,
  personality, behavior, providers, tasks, and system/audit information.
- PostgreSQL: Core-owned persistence. Runtime and dashboard must not access it directly.

Still outside the current implemented scope: external platform adapters (WhatsApp,
Telegram, Discord), deployment automation, CI/CD, and live validation against an
operator-provided PostgreSQL database or external model provider.

## Architecture

- The agreed architecture is a **modular monolith**, not a microservices system.
- `apps/core` (Go) is the central authority for owner identity, authorization, domain
  policy, orchestration, task lifecycle, and PostgreSQL access.
- `apps/ai-runtime` (Python) performs AI/runtime work and provider integration. It
  receives only the non-secret provider policy it needs from Core, resolves API keys
  from its own environment, and must never connect directly to PostgreSQL.
- `apps/dashboard` is a UI client. It communicates with Core APIs and must not contain
  domain policy or direct database access.
- `apps/interfaces` is reserved for future platform adapters. Do not add an adapter
  without a concrete, approved platform requirement.
- `packages/contracts` and `packages/shared` are reserved for genuinely shared
  contracts/utilities; avoid speculative placeholder packages.
- Keep Core modules internally separated. Extract a component into another service only
  when a demonstrated requirement justifies it and the owner approves it.

### Core module boundaries

Implemented Core modules currently include:
`auth`, `conversation`, `memory`, `personality`, `behavior`, `orchestration`,
`tasks`, and `audit`. `internal/app` composes modules and exposes HTTP handlers.
Modules must not import one another's private implementation; coordinate through explicit
application interfaces or shared contracts.

### Data and trust boundaries

- PostgreSQL is owned exclusively by Core.
- Runtime calls are authenticated with the internal service token. Fail closed when the
  token is absent or invalid.
- Owner-facing routes require owner authentication except for explicitly public
  authentication/bootstrap and health endpoints.
- Provider policy is non-secret. Never send API key values, owner PINs, session tokens,
  database URLs, or other credentials to the Runtime as policy data.
- Memory extraction is a proposal, not authorization to persist. Core applies memory
  quality, sensitivity, scope, deduplication, approval, and deletion rules.
- Proactive behavior and background tasks must respect explicit permissions, quiet hours,
  cooldowns, limits, cancellation, and registered task handlers. Never add hidden
  monitoring or unbounded autonomous execution.

## Directory responsibilities

| Path | Responsibility |
|---|---|
| `apps/core` | Go HTTP API, policy/orchestration, domain modules, PostgreSQL and migrations |
| `apps/ai-runtime` | Python FastAPI runtime and provider integrations; no database access |
| `apps/dashboard` | Vue 3 + Vite + TypeScript + Tailwind CSS 4 owner dashboard |
| `apps/interfaces` | Future platform adapters; currently reserved |
| `packages/contracts` | Shared API/event contracts when needed |
| `packages/shared` | Shared utilities/types when needed |
| `infrastructure` | Local infrastructure notes and future deployment configuration |
| `docs` | Architecture, decisions, setup, implementation status, audits, and security |

## Language and tooling conventions

### Go (`apps/core`)

- Follow the version pinned/declared by the repository's Go toolchain and module files.
- Keep `cmd/` for executable entrypoints, `internal/` for private packages, and
  `migrations/` for SQL migration pairs.
- Use `log/slog` structured JSON logging and environment-based configuration.
- Keep HTTP handlers thin; compose dependencies in the application/entrypoint layer.
- Validate with `gofmt`, `go vet ./...`, `go test ./...`, and `go build ./...`.
- Do not edit an applied migration. Add a new numbered up/down pair.

### Python (`apps/ai-runtime`)

- Use `uv`, `pyproject.toml`, and the committed `uv.lock`.
- Keep dependencies minimal; do not add large ML frameworks without a concrete provider
  or model requirement.
- Use type hints, Pydantic configuration, and structured JSON logging.
- Validate with `uv run pytest`, `uv run ruff check .`, and `uv lock --check`.
- Never add a PostgreSQL driver or direct database access to this application.

### Vue / TypeScript (`apps/dashboard`)

- Use Vue 3 Composition API with `<script setup lang="ts">`, Vue Router, and strict
  TypeScript. Do not convert the dashboard to Nuxt.
- Use Tailwind CSS 4 tokens from `src/assets/main.css`; do not introduce a
  `tailwind.config.js` unless the stack is deliberately changed.
- Follow RTL/logical property conventions (`ms-`, `me-`, `ps-`, `pe-`, `start-`,
  `end-`) and include dark-mode variants for styled elements.
- Keep reusable primitives under `src/components/ui/`, shared wrappers under
  `src/components/common/`, and layouts under `src/components/layout/`.
- Preserve TailAdmin MIT license and attribution in `apps/dashboard/LICENSE`,
  `apps/dashboard/README.md`, and relevant documentation.
- Validate with `pnpm --dir apps/dashboard type-check`, `lint`, and `build`.

### JavaScript package management

- Use **pnpm exclusively**. Do not use npm or yarn to install dependencies.
- Keep the root `pnpm-lock.yaml` authoritative. Do not commit `package-lock.json`
  or `yarn.lock`.
- Avoid unnecessary root dependencies and duplicated installations.

## Security requirements

- Never commit real credentials, database passwords, API keys, tokens, private keys,
  owner PINs/PIN hashes, session material, or personal data.
- Commit only sanitized `.env.example` templates. Real `.env` files remain local and
  ignored by Git.
- Never print secrets in logs, docs, errors, or test output. Do not log full database
  connection URLs.
- Bind local services to loopback by default. Do not expose development services publicly.
- Do not modify PostgreSQL system configuration, create another cluster, or add a database
  container as a shortcut.
- Treat any committed secret as compromised and rotate it; do not attempt to solve a leak
  solely by rewriting Git history.
- Preserve owner approval and restricted-scope rules for sensitive memory operations.

## Database and migration conventions

- PostgreSQL is owned by `apps/core` only. Use the existing native PostgreSQL installation
  described in setup documentation; do not create another cluster.
- Migrations are SQL up/down pairs in `apps/core/migrations/` using
  `NNNNNN_description.up.sql` and `NNNNNN_description.down.sql`.
- Migrations are embedded in the Core binary. Apply them only with the documented migration
  runner and an explicitly configured database URL.
- Never edit an applied migration or drop/recreate an existing database, role, schema, or
  user data as part of routine development.
- PostgreSQL integration tests are opt-in and must use a dedicated development/testing
  database; their harness must isolate its test schema.

## Testing and reporting

- Add or update tests for changed behavior.
- Prefer unit tests that do not require external services. Keep live PostgreSQL and external
  provider smoke tests opt-in.
- Report validation categories separately: unit tests, integration tests, E2E tests, and
  live-environment verification. A skipped live test is not a passing live verification.
- Review `git diff` for unrelated edits, accidental deletions, generated output, and
  secrets before committing or opening a PR.
- Do not claim production readiness solely because local unit/build checks pass.

## Git and branch workflow

- Use short-lived feature branches and reviewed PRs:
  `feature/* -> develop -> staging -> main` (documentation branches may use
  `docs/*`).
- Do not push directly to `develop`, `staging`, or `main`; use reviewed pull requests.
- Do not force-push, reset shared branches, rewrite history, or run destructive cleanup.
- Do not delete unrelated files. Preserve governance files (`SECURITY.md`, `.github/*`)
  unless the task explicitly changes them.
- Commit only when the task explicitly authorizes a commit. Keep commits scoped and
  descriptive.

## Decision and safety rules

- Do not introduce Redis, Kafka, Kubernetes, brokers, service meshes, or other speculative
  infrastructure without a demonstrated requirement and explicit approval.
- Ask before major architectural changes, new service boundaries, new infrastructure
  dependencies, schema-destructive migrations, or framework/package-manager changes.
- If documentation and implementation disagree, inspect the code and tests, then correct
  the documentation; do not blindly follow stale statements.
- Record unresolved decisions and missing prerequisites instead of guessing.
