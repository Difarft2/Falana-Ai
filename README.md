# Falana AI (FALA)

**Falana AI** is a personal AI companion project implemented as a **modular monolith**
with a Go core, a Python AI runtime, a Vue dashboard, and PostgreSQL.

## Implemented capabilities (Phases 2–8)

- **Go core (`apps/core`)**: orchestrator, policy authority, owner authentication (Argon2id
  PIN, lockout, expiry, DB-backed sessions), and owner of PostgreSQL. Domain modules live
  under `internal/modules/{auth,conversation,memory,personality,behavior,audit,orchestration,tasks}`.
- **AI runtime (`apps/ai-runtime`)**: provider-agnostic FastAPI runtime with explicit
  multi-model routing, bounded retries/fallback, fixed immutable Fala core identity,
  adaptive personality sanitization, behavior guidance, heuristic memory candidate
  extraction, internal service token auth, and structured redacted logging. No PostgreSQL
  driver or direct database access.
- **Permanent memory engine**: separate from conversation history, with revisions,
  relations, sensitivity/permission scopes, dedupe, expiry, and lexical+recency+importance
  retrieval. Memory candidates are extracted by the runtime but stored only by core policy
  (explicit request or high-confidence durable patterns, max 3 per turn, secrets rejected);
  implicitly extracted sensitive memories wait as `pending` for owner approval.
- **Companion behavior**: versioned profiles/presets, capability flags, quiet hours,
  cooldown, daily proactive limits, prohibited hidden-monitoring rejection, and trigger
  lifecycle (scheduled → delivered/cancelled/expired).
- **Background tasks**: persistent queue with worker polling, retry/backoff, cancellation,
  bounded handler execution timeout, registered task type validation, lifecycle events, and
  built-in handlers (`noop`, `memory_maintenance`, `proactive_check`).
- **Dashboard (`apps/dashboard`)**: Vue 3 + Tailwind CSS 4 UI over `/api/v1` with owner
  sign-in/setup, conversations/chat, memories, personality, behavior, providers, tasks, and
  system/audit views. Uses TailAdmin Vue (MIT) primitives with RTL/logical properties and
  dark mode support.

When `FALA_DATABASE_URL` is unset, the core falls back to in-memory repositories for local
development (data does not survive process restarts). PostgreSQL is the persistence boundary
for production use; all schema changes are SQL migration pairs in `apps/core/migrations/`.

## Implemented structure

```text
.
├── AGENTS.md                      # Project rules for AI coding agents and contributors
├── apps/
│   ├── core/                      # Go central orchestrator, policy authority, PostgreSQL owner
│   ├── ai-runtime/                # Python FastAPI AI runtime (no database access)
│   ├── dashboard/                 # Vue 3 + Vite + TypeScript + Tailwind CSS 4 dashboard
│   └── interfaces/                # Future platform adapters (documentation only for now)
├── packages/
│   ├── contracts/                 # Shared API/event contracts (documentation only for now)
│   └── shared/                    # Shared development utilities/types (documentation only for now)
├── infrastructure/                # Local infrastructure notes and future deployment config
├── docs/
│   ├── architecture/
│   ├── decisions/
│   ├── development/
│   └── security/
├── package.json                   # pnpm workspace root scripts
├── pnpm-workspace.yaml
└── pnpm-lock.yaml
```

## Technology baseline

| Area | Implementation |
|---|---|
| Core | Go 1.27.5, Chi v5, pgx v5, golang-migrate v4, `log/slog` |
| AI Runtime | Python 3.14, FastAPI, Uvicorn, `httpx`, pydantic-settings, `uv` |
| Dashboard | Vue 3.5, Vite 6, TypeScript 5.7, Tailwind CSS 4, Reka UI, pnpm workspace |
| Database | Native PostgreSQL 18.7 (no container or cluster is created by this repo) |

The dashboard integrates the TailAdmin Vue free template (MIT) as its UI foundation; see
[docs/development/dashboard.md](docs/development/dashboard.md) for attribution and the
retained/removed inventory.

## Local commands

```bash
# AI Runtime (start first so core can reach it)
cd apps/ai-runtime
uv sync
# export FALA_INTERNAL_SERVICE_TOKEN to the same value used by the core
uv run fala-ai-runtime

# Core
cd apps/core
# optional: set -a && . ./.env && set +a
go run ./cmd/fala-core

# Dashboard (from repository root; Vite proxies /api -> 127.0.0.1:8080)
pnpm install
pnpm dev:dashboard
pnpm build:dashboard
```

Full setup and validation instructions are in [docs/development/setup.md](docs/development/setup.md).
The core and AI runtime provide `.env.example` templates. The Go core reads only process
environment variables and does not load `.env` automatically; load the file into the shell
before starting (`set -a && . ./.env && set +a`) or export the variables directly. The
Python runtime loads `apps/ai-runtime/.env` automatically via `pydantic-settings` when run
from that directory. Real `.env` files, credentials, and secrets must not be committed.

## Validation

```bash
# Dashboard
pnpm --dir apps/dashboard type-check
pnpm --dir apps/dashboard lint
pnpm --dir apps/dashboard build

# Core
cd apps/core && gofmt -l . && go vet ./... && go test ./... && go build ./...

# Core <-> real Python runtime E2E (tagged)
cd apps/core && go test -tags=e2e ./internal/app -run TestE2EPhase8FlowWithRealRuntime -v

# AI Runtime
cd apps/ai-runtime && uv run pytest && uv run ruff check . && uv lock --check
```

The PostgreSQL integration harness is opt-in (`-tags=integration` with
`FALA_TEST_DATABASE_URL`, isolated schema per test) and skips cleanly without credentials;
live execution remains pending until local PostgreSQL credentials are available. The HTTP
flow is validated with in-memory repositories plus the real Python runtime process. The
OpenAI-compatible live smoke test is opt-in and skips unless operator-provided endpoint and
credential environment variables are supplied.

## Documentation

- [Documentation index](docs/README.md)
- [Architecture overview](docs/architecture/overview.md)
- [Stage 3 — System, API, and behavioral contracts](docs/architecture/STAGE-3-SYSTEM-API-BEHAVIORAL-CONTRACTS.md)
- [Stage 4 — Domain and data architecture](docs/architecture/STAGE-4-DOMAIN-DATA-ARCHITECTURE.md)
- [Core module boundaries](docs/architecture/core-modules.md)
- [Implementation status (Phases 2–8)](docs/development/implementation-status.md)
- [Decisions / ADRs](docs/decisions/)
- [Development setup](docs/development/setup.md)
- [Dashboard template integration](docs/development/dashboard.md)
- [Security baseline](docs/security/security-baseline.md)
- [Security policy](SECURITY.md)

## Branch and release flow

Use short-lived feature branches and promote changes through reviewed pull requests:

```text
feature/* -> develop -> staging -> main
```

- `develop`: daily integration target.
- `staging`: release validation.
- `main`: production-ready history.
- Do not push directly to `develop`, `staging`, or `main`; open reviewed pull requests instead.

## Security

See [SECURITY.md](SECURITY.md). Never commit credentials, API keys, access tokens, PIN
hashes, or real environment files. Keep local configuration in ignored `.env` files.
