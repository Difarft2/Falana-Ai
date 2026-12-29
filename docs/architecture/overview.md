# Architecture Overview

## Current architecture

Falana AI is a **modular monolith** with one central Go Core, a separate Python AI Runtime,
a Vue dashboard, and PostgreSQL. The Core is the authority for owner authentication,
authorization, domain policy, orchestration, task lifecycle, and persistence. The Runtime
performs AI processing and model/provider integration. The dashboard is a client of Core
APIs, not a second source of business rules.

```text
Owner
  |
  v
Vue Dashboard  ---- HTTP /api/v1 ---->  Go Core (modular monolith)
                                           |       |
                                           |       +---- PostgreSQL
                                           |
                                           +---- authenticated internal HTTP ----> Python AI Runtime
                                                                                       |
                                                                                       +---- model providers
```

The Runtime does not connect to PostgreSQL. Provider credentials are resolved from Runtime
environment variables; Core sends only non-secret provider policy. Future platform
interfaces (for example messaging adapters) are not part of the current implementation.

## Component responsibilities

| Component | Responsibility | Boundary |
|---|---|---|
| `apps/core` | Owner auth, authorization, policy, orchestration, domain modules, background tasks, HTTP API | Sole owner of PostgreSQL connectivity and migrations |
| `apps/ai-runtime` | AI request processing, provider routing/fallback, personality/behavior context, memory candidate extraction | Authenticated internal API; no database access |
| `apps/dashboard` | Owner-facing UI for chat, memories, personality, behavior, providers, tasks, and system/audit | Calls Core APIs; no direct Runtime or database access |
| PostgreSQL | Durable application state | Accessed only by Core |
| External model providers | Model inference | Credentials remain in Runtime environment |

## Core domain modules

The Go Core currently composes these modules under `apps/core/internal/modules`:

- `auth`: owner PIN lifecycle, lockout, sessions, and authorization.
- `conversation`: conversation and message lifecycle.
- `memory`: permanent memories, quality controls, revisions, relations, retrieval, and approval.
- `personality`: fixed identity and versioned adaptive profiles.
- `behavior`: behavior profiles, permissions, quiet hours, and proactive triggers.
- `orchestration`: provider policy, Runtime client, AI task/attempt tracking.
- `tasks`: bounded background task queue, handlers, retries, cancellation, and events.
- `audit`: owner-visible security and lifecycle events.

See [Core Module Boundaries](core-modules.md) for package-level dependency rules.

## Technology baseline

The repository pins or declares the supported versions in its toolchain and lockfiles:

- Go: see `apps/core/go.mod` and toolchain configuration.
- Python: see `apps/ai-runtime/.python-version`, `pyproject.toml`, and `uv.lock`.
- Dashboard: Vue 3, Vite, TypeScript, Tailwind CSS 4, and pnpm workspace.
- Database: PostgreSQL; the repository does not provision or reconfigure a database cluster.

Use the committed lockfiles as the source of truth rather than copying version numbers from
an old environment report.

## Runtime and security boundaries

- Owner-facing Core APIs require an authenticated owner session except explicitly public
  bootstrap/authentication and health endpoints.
- Core-to-Runtime calls use the internal service token and fail closed when it is missing.
- Runtime validates the non-secret provider policy and resolves provider keys from its
  own environment.
- Memory extraction returns candidates. Core applies persistence policy, sensitivity and
  permission scopes, duplicate checks, owner approval, and soft deletion.
- Proactive behavior must respect owner-configured permissions, quiet hours, cooldowns,
  and frequency limits. Background tasks must use registered handlers, bounded execution,
  and cancellation.
- Structured logs must redact credentials and sensitive values.

## Deployment scope and verification

The repository currently documents local development. It does not include a production
deployment topology, public reverse proxy, platform adapters, or CI/CD automation.
The local validation status and outstanding live checks are tracked in
[Implementation Status](../development/implementation-status.md).

Do not interpret successful unit tests or builds as proof of live PostgreSQL, external
provider, or production deployment readiness.
