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
- Migrations are embedded and applied explicitly via `go run ./cmd/fala-migrate`.

## Network defaults

- Core HTTP and AI runtime bind to `127.0.0.1` by default.
- No reverse proxy, public exposure, TLS termination, or authentication layer is configured
  yet; do not expose these development services publicly.
- `/healthz` and `/readyz` are unauthenticated scaffolding endpoints intended for local
  development. Readiness responses avoid returning connection details or credentials.

## Logging and error handling

- Both services produce structured logs (Go `log/slog` JSON; Python JSON formatter).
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
