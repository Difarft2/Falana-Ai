# Security Baseline

## Secrets and environment configuration

- Never commit real credentials, API keys, tokens, private keys, database passwords, PINs
  or PIN hashes, or personal data. The repository is public.
- Local configuration belongs in ignored `.env` files. Commit only `.env.example` files
  containing placeholders.
- Go core configuration is read only from process environment variables (`FALA_*`); it
  does not load `.env` automatically. Load an ignored local `.env` into the environment
  (`set -a && . ./.env && set +a`) or export variables directly. Python runtime
  configuration is read from `FALA_AI_RUNTIME_*` environment variables and an ignored
  `apps/ai-runtime/.env` loaded by `pydantic-settings` (process environment takes
  precedence). Database connection URLs are never logged; malformed-URL errors are reported
  without echoing the connection string.
- Use `\password` in `psql` to set the local application role password interactively rather
  than placing it in shell history or documentation.
- Treat any leaked secret as compromised and rotate it immediately.

## Database

- Native PostgreSQL 18.7 is provided by the developer. The repository does not install or
  reconfigure PostgreSQL and does not create clusters.
- Only `apps/core` owns database connectivity and migrations. The AI runtime has no
  PostgreSQL driver or access.
- Use a dedicated non-superuser application role (documented placeholder: `fala_app`) and
  database (`fala`). Do not use the `postgres` superuser for normal application access.
- Migrations are embedded and applied explicitly via `go run ./cmd/fala-migrate`; schema
  changes are new numbered up/down pairs and applied migrations are never edited.
- PostgreSQL integration tests are opt-in (`-tags=integration`, `FALA_TEST_DATABASE_URL`)
  and isolate each test in a unique schema that they create and drop. They must target a
  development/testing database, never production, and must not alter server configuration.

## Provider and memory policy boundaries

- Provider policy stores only non-secret fields. Literal secret fields such as `api_key`
  are rejected by strict request decoding in Core and by Python policy validation.
- `api_key_env` must match `^FALA_PROVIDER_[A-Z0-9_]{1,48}$` in both Core and runtime,
  preventing policy from resolving unrelated secrets such as the internal service token or
  database URL.
- `base_url` must be an `http(s)` URL with no embedded credentials, query string, or
  fragment (maximum 500 characters).
- Disabled providers remain listed for management but are excluded from Core routing and
  never selected by the Python registry even when explicitly preferred.
- Provider error messages and logs are sanitized: upstream response bodies, API keys,
  authorization headers, and connection URLs are not exposed.
- Permanent memory secrets are rejected. Implicit sensitive/restricted extractions require
  owner approval and remain pending/unretrievable until then. Restricted memories require
  explicit restricted-scope retrieval. Soft deletion hides memories while preserving
  revision history.

## Network defaults

- Core HTTP and AI runtime bind to `127.0.0.1` by default.
- No reverse proxy, public exposure, or TLS termination is configured; do not expose these
  development services publicly.
- Owner API routes under `/api/v1` (except `/auth/status`, `/setup`, `/login`, `/logout`)
  require an owner session cookie (HttpOnly, SameSite=Lax) or Bearer session token.
- Internal core endpoints and Python runtime `/v1/*` endpoints require
  `X-Internal-Service-Token` and fail closed when the token is unset.
- `/healthz` and `/readyz` remain unauthenticated liveness/readiness endpoints and avoid
  returning connection details or credentials.

## Logging and error handling

- Both services produce structured logs (Go `log/slog` JSON; Python JSON formatter).
- Python structured logging recursively redacts sensitive keys (authorization, token,
  secret, password, pin, api_key, cookie, credential) and sensitive text patterns in
  nested mappings and lists.
- Avoid logging request bodies, credentials, tokens, or full connection strings.
- Readiness check errors log only a generic status and error object; do not include
  `FALA_DATABASE_URL` in errors or logs.

## Dependency and build hygiene

- Use pnpm for JavaScript/TypeScript and `uv` with lockfiles for Python.
- Keep lockfiles committed (`pnpm-lock.yaml`, `uv.lock`, `go.sum`) and review dependency
  changes. Avoid prerelease/beta packages.
- `.env`, virtual environments, `node_modules`, build output, logs, caches, and local
  private specs are ignored by `.gitignore`.
- No CI/CD pipelines, deployment automation, or secret-scanning workflows are added in this
  foundation; these remain open items for the developer.
