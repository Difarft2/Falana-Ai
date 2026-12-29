# Architecture Overview

## Current state

Falana AI is a **modular monolith** on a single development machine. The Go core owns
orchestration, policy, authentication, conversation history, permanent memory, companion
behavior, background tasks, and PostgreSQL. The Python runtime handles AI provider routing
and response generation without direct database access. The Vue dashboard consumes the core
HTTP API.

```text
apps/
├── core          Go 1.27 modular monolith (HTTP API, config, logging, PostgreSQL, migrations)
├── ai-runtime    Python 3.14 FastAPI runtime (config, JSON logging, health endpoint)
├── dashboard     Vue 3 + Vite + TypeScript + Tailwind CSS 4 UI shell
└── interfaces    Reserved for future platform adapters (no code yet)
packages/
├── contracts     Reserved for shared API/event contracts (no code yet)
└── shared        Reserved for shared utilities/types (no code yet)
infrastructure/   Local infrastructure notes; native PostgreSQL is the database
```

## Component responsibilities

| Component | Responsibility | Current boundary |
|---|---|---|
| `apps/core` | Central orchestrator, domain logic, policy, persistence, HTTP API | Owns PostgreSQL pool/migrations; exposes `/api/v1`, `/internal`, `/healthz`, `/readyz` |
| `apps/ai-runtime` | AI runtime and model integration layer | Independent Python process; provider-agnostic routing/fallback; no DB driver or DB access |
| `apps/dashboard` | Web interface | Vue SPA using owner auth and `/api/v1` views for chat, memory, personality, behavior, providers, tasks, system |
| PostgreSQL 18.7 | Native local database | Managed by developer's native installation; no container created here |

## Technology choices and versions

Runtime versions available locally and used for validation:

- Go 1.27.5
- Python 3.14.10 (project `.venv`, managed by `uv` 0.13.15)
- Node.js 22.24.0
- pnpm 12.28.0
- PostgreSQL 18.7 (native)
- Docker 29.10.2 (installed locally; not used by this foundation)

Declared dependencies are locked in `apps/core/go.mod` / `go.sum`,
`apps/ai-runtime/pyproject.toml` / `uv.lock`, and repository-root `pnpm-lock.yaml`.

## Deployment and infrastructure state

No Docker Compose stack, Nginx configuration, reverse proxy, CI/CD workflow, or deployment
is introduced yet. The previous repository README described a future multi-container
deployment; that is not implemented in this foundation. A deployment topology is an open
decision recorded in the decisions section.

## Explicit non-goals

- No Redis, Kafka, Kubernetes, message brokers, or additional infrastructure.
- No modification of native PostgreSQL system configuration.
- No platform adapters or deployment/CI automation yet.
- Live PostgreSQL validation remains pending local credentials (see
  `docs/development/implementation-status.md`).
