# Local Development Setup

## Prerequisites (verified local environment)

| Tool | Version used |
|---|---|
| Go | 1.27.5 |
| Python | 3.14.10 |
| Node.js | 22.24.0 |
| pnpm | 12.28.0 |
| uv | 0.13.15 |
| PostgreSQL | 18.7 (native service, accepting connections on port 5432) |
| Docker | 29.10.2 (not required by this foundation) |

Do not use npm or yarn to install JavaScript dependencies. Use pnpm for all JS/TS work.

## PostgreSQL setup

The repository does not install PostgreSQL, initialize a cluster, or modify PostgreSQL
configuration. It also does not assume that a FALA role or database already exists. The
native PostgreSQL 18.7 service is expected to be running locally on port 5432.

### Verification status

On 2026-12-29 the native service was active and accepting connections
(`/run/postgresql:5432`). From the unprivileged local shell, role/database state could not
be queried:

- `sudo -n -u postgres psql` reported that a password is required.
- A local peer connection as OS user `difarft` failed with
  `FATAL: role "difarft" does not exist`.
- A TCP connection as `postgres` failed with `fe_sendauth: no password supplied`.

These results only show that the current session lacked PostgreSQL credentials; they do
not establish whether the FALA role or database exists. Verify them explicitly from a
shell with PostgreSQL administrator access (for example an interactive
`sudo -u postgres psql`).

### Verify existing role and database

Run as a PostgreSQL administrator. Do not create or modify anything until you have checked
the current state:

```sql
SELECT rolname, rolsuper, rolcanlogin
FROM pg_roles
WHERE rolname = 'fala_app';

SELECT datname, pg_get_userbyid(datdba) AS owner
FROM pg_database
WHERE datname = 'fala';
```

### Create the role and database if missing

Use a dedicated non-superuser application role. Do not use the `postgres` superuser for the
application connection. Set the password interactively with `\password`; do not put a real
password in SQL, documentation, or shell history:

```sql
CREATE ROLE fala_app NOSUPERUSER NOCREATEDB NOCREATEROLE LOGIN;
\password fala_app
CREATE DATABASE fala OWNER fala_app;
```

If the role/database already exist, inspect their attributes and owner and leave them in
place unless a change is explicitly needed. Never drop or recreate existing objects.
The role/database names `fala_app` and `fala` are documented placeholders; use the actual
approved local names if different.

### Local environment for the Core

The Go core reads **only process environment variables**; it does **not** load `.env`
automatically. The `.env` file is a convenient ignored local reference:

```bash
cd apps/core
cp .env.example .env
# Edit .env locally and set FALA_DATABASE_URL using the verified local role/database.
```

Load it into the shell before running any core command:

```bash
set -a
. ./.env
set +a
```

`set -a` exports every variable assigned by sourcing the file. Plain `KEY=value` values work
in this form; quote values containing spaces or shell-special characters. Alternatively,
export variables directly in your shell instead of using a `.env` file. Percent-encode
password characters that are special inside a URL (for example `@` as `%40`). Never commit
the real `.env` or print credentials in logs or documentation.

Check migrations and the HTTP service:

```bash
cd apps/core
set -a && . ./.env && set +a
go run ./cmd/fala-migrate
go run ./cmd/fala-core
curl http://127.0.0.1:8080/healthz
curl http://127.0.0.1:8080/readyz
```

Readiness states:

- `FALA_DATABASE_URL` unset: `/readyz` returns `503` with `database: "not_configured"`.
- `FALA_DATABASE_URL` set but database unreachable: core still starts and `/readyz` returns
  `503` with `database: "unavailable"`.
- Database reachable: `/readyz` returns `200` with `database: "ok"`.
- `/healthz` is liveness only and returns `200` independently of PostgreSQL.

## Dashboard

The dashboard is a pnpm workspace member. Install and run from the repository root:

```bash
pnpm install
pnpm dev:dashboard       # or: pnpm --dir apps/dashboard dev
pnpm build:dashboard     # type-check + production build
pnpm typecheck:dashboard
pnpm lint:dashboard
```

It can also be operated from its own directory once workspace dependencies are installed:

```bash
cd apps/dashboard
pnpm dev
pnpm build
```

The `lint` script runs ESLint in check-only mode (without `--fix`); use `pnpm --dir
apps/dashboard exec eslint . --fix` when you explicitly want automatic fixes.

The dashboard API client uses same-origin `/api/v1`; during development Vite proxies `/api`
to `http://127.0.0.1:8080`. No frontend environment variables or `.env.example` are required.
Start the AI runtime and core first, then open the dashboard; the first visit redirects to
`/setup` to create the owner PIN.

## Core

```bash
cd apps/core
go vet ./...
go test ./...
go build ./...
go run ./cmd/fala-core
```

Configuration is read from process environment variables (see `apps/core/.env.example`):

- `FALA_ENV` (default `local`)
- `FALA_HTTP_ADDR` (default `127.0.0.1:8080`)
- `FALA_LOG_LEVEL` (default `info`)
- `FALA_DATABASE_URL` (optional; when absent the core uses in-memory repositories for local
  development and `/readyz` reports database not configured)
- `FALA_AI_RUNTIME_URL` (default `http://127.0.0.1:8001`)
- `FALA_INTERNAL_SERVICE_TOKEN` (shared internal token; fail-closed when empty)
- `FALA_COOKIE_SECURE` (default `false`; set `true` behind HTTPS)
- `FALA_TASK_WORKER_ENABLED` (default `true`)
- `FALA_TASK_TIMEOUT_SECONDS` (default `45`, range 1–600; bounds each background handler execution)

Reminder: load `apps/core/.env` into the environment with `set -a; . ./.env; set +a`, or
export the variables directly. The core does not parse `.env` itself.

Migrations use embedded SQL files and require `FALA_DATABASE_URL` in the process
environment:

```bash
go run ./cmd/fala-migrate
```

## AI Runtime

```bash
cd apps/ai-runtime
uv sync
uv run pytest
uv run ruff check .
uv run fala-ai-runtime
```

The project uses a project-local `.venv` with Python 3.14, locked in `uv.lock`. Settings
come from `FALA_AI_RUNTIME_*` environment variables and, when the runtime is started from
`apps/ai-runtime`, an ignored local `.env` loaded by `pydantic-settings` (see
`.env.example`). Process environment variables take precedence over `.env`. The runtime
exposes public `GET /healthz` on `127.0.0.1:8001`; `/v1/*` and `/internal/*` require
`X-Internal-Service-Token` matching `FALA_INTERNAL_SERVICE_TOKEN` (fail-closed when empty).
Docs UI (`/docs`, `/openapi.json`) is disabled unless `FALA_AI_RUNTIME_DOCS_ENABLED=true`.

Additional runtime settings:

- `FALA_AI_RUNTIME_PROVIDER_TIMEOUT_SECONDS` (default `30`, range >0–120)
- `FALA_AI_RUNTIME_PROVIDER_MAX_ATTEMPTS` (default `2`, range 1–4)
- `FALA_AI_RUNTIME_PROVIDER_RETRY_BACKOFF_SECONDS` (default `0.05`)
- `FALA_AI_RUNTIME_PROVIDER_MAX_RETRY_AFTER_SECONDS` (default `30`, range 0–300)
- `FALA_AI_RUNTIME_MAX_HISTORY_MESSAGES` (default `40`, range 1–200)

Provider API key environment variables must follow `FALA_PROVIDER_[A-Z0-9_]+` (prefix
`FALA_PROVIDER_`, uppercase letters/digits/underscores, 1–48 chars after the prefix).

Provider policy defaults to the deterministic local `echo` provider when
`FALA_AI_RUNTIME_PROVIDERS` is empty. When the core has provider policies configured, each
chat request sends that non-secret policy to the runtime, which builds the request routing
registry from it and resolves any API key from the named environment variable. For
OpenAI-compatible endpoints, use `api_key_env` naming an environment variable that holds the
secret; never store literal API keys in the core, request payload, or repository.

Optional live OpenAI-compatible smoke test (skips unless explicitly configured; never put
the key in provider JSON or logs):

```bash
cd apps/ai-runtime
FALA_LIVE_PROVIDER_BASE_URL='https://provider.example/v1' \
FALA_LIVE_PROVIDER_MODEL='your-model' \
FALA_PROVIDER_LIVE_KEY='<operator-provided-key>' \
uv run pytest tests/test_live_smoke.py -v
```

For the end-to-end flow, start the runtime and core with the same
`FALA_INTERNAL_SERVICE_TOKEN`, then run the tagged E2E test:

```bash
cd apps/core
go test -tags=e2e ./internal/app -run TestE2EPhase8FlowWithRealRuntime -v
```

## PostgreSQL integration harness

The Go integration tests under `apps/core/internal/integration` are opt-in and require the
`integration` build tag plus `FALA_TEST_DATABASE_URL` pointing at a development/testing
database. Each test creates a unique `fala_it_*` schema, applies embedded migrations inside
that schema via `database.MigrateSchema`, and drops only its own schema on cleanup. It does
not use or modify PostgreSQL server configuration or existing schemas.

```bash
cd apps/core
FALA_TEST_DATABASE_URL='postgres://fala_app:<password>@127.0.0.1:5432/fala_test?sslmode=disable' \
go test -tags=integration ./internal/integration -v
```

If `FALA_TEST_DATABASE_URL` is unset, the tests skip cleanly. Run live migration checks
separately with `FALA_DATABASE_URL` and `go run ./cmd/fala-migrate`.

## Validation summary

```bash
# Root workspace
pnpm install --frozen-lockfile
pnpm --dir apps/dashboard type-check
pnpm --dir apps/dashboard lint
pnpm --dir apps/dashboard build

# Go core
cd apps/core && gofmt -l . && go vet ./... && go test ./... && go build ./...
cd apps/core && go vet -tags=integration ./internal/integration
# with an isolated test DB:
# FALA_TEST_DATABASE_URL=... go test -tags=integration ./internal/integration -v

# Python AI runtime
cd apps/ai-runtime && uv run pytest && uv run ruff check . && uv lock --check
```

## Troubleshooting notes

- `pnpm install` requires approved build scripts for `esbuild`; this is recorded in
  `pnpm-workspace.yaml` as `allowBuilds: esbuild: true`.
- The Python test run emits a Starlette deprecation warning about `httpx` vs `httpx2` in
  the current FastAPI test client dependency chain; tests pass and no runtime behavior is
  affected. Revisit when upstream stabilizes `httpx2` support.
