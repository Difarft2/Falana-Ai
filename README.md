# Falana AI (FALA)

**Falana AI** is a personal AI companion project. This repository contains the local
foundation for a **modular monolith** with a Go core, a Python AI runtime, and a Vue
dashboard.

> This is the initial local project foundation. FALA business features, AI provider
> integrations, and orchestration logic are not implemented yet.

## Implemented structure

```text
.
├── AGENTS.md                      # Project rules for AI coding agents and contributors
├── apps/
│   ├── core/                      # Go central orchestrator foundation
│   ├── ai-runtime/                # Python FastAPI runtime foundation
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
| Core | Go 1.27.5, Chi v5, pgx v5, golang-migrate v4, standard `log/slog` |
| AI Runtime | Python 3.14, FastAPI, Uvicorn, pydantic-settings, `uv` |
| Dashboard | Vue 3.5, Vite 6, TypeScript 5.7, Tailwind CSS 4, Reka UI, pnpm workspace |
| Database | Native PostgreSQL 18.7 (no container or cluster is created by this repo) |

The dashboard integrates the TailAdmin Vue free template (MIT) as its UI foundation; see
[docs/development/dashboard.md](docs/development/dashboard.md) for attribution and the
retained/removed inventory.

## Local commands

```bash
# Dashboard (from repository root)
pnpm install
pnpm dev:dashboard
pnpm build:dashboard

# Core
cd apps/core
go run ./cmd/fala-core

# AI Runtime
cd apps/ai-runtime
uv sync
uv run fala-ai-runtime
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
pnpm --dir apps/dashboard build
pnpm --dir apps/dashboard lint

# Core
cd apps/core && go vet ./... && go test ./... && go build ./...

# AI Runtime
cd apps/ai-runtime && uv run pytest && uv run ruff check .
```

## Documentation

- [Architecture overview](docs/architecture/overview.md)
- [Core module boundaries](docs/architecture/core-modules.md)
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
