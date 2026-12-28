# Architecture Overview

## Current state

Falana AI is initialized as a lean **modular monolith** on a single development machine.
Only scaffolding, configuration, health endpoints, and reusable UI primitives exist. No
orchestrator, agent, memory, model-provider, or business logic is implemented.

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
| `apps/core` | Central orchestrator, domain logic, persistence, HTTP API | Owns PostgreSQL pool and migrations; exposes `/healthz` and `/readyz` |
| `apps/ai-runtime` | AI runtime and model integration layer | Independent Python process; exposes `/healthz`; no AI providers or DB access |
| `apps/dashboard` | Web interface | Static Vue SPA shell; no API calls or business views yet |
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

## Explicit non-goals for this foundation

- No FALA dashboard business functionality.
- No AI provider or model integration.
- No orchestrator, agent, memory, or conversation logic.
- No Redis, Kafka, Kubernetes, or additional infrastructure.
- No modification of native PostgreSQL system configuration.
