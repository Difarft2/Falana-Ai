# FALA Integration and Security Audit Report

**Date:** 2026-12-29  
**Branch:** feature/initial-local-foundation  
**Scope:** PostgreSQL migrations/adapters, provider integration, permanent memory quality, and
provider/memory security boundaries.

> This report reflects the current modular-monolith implementation. It supersedes an
> earlier foundation audit that described removed scaffold mechanisms such as PIN cookies
> and environment-variable PIN hashes.

## 1. PostgreSQL schema and repository audit

- Migrations are numbered SQL pairs under `apps/core/migrations/`:
  - `000002_init`: conversations/messages baseline.
  - `000003_phase2_7_platform`: owner credentials/sessions, provider policy, AI tasks and
    attempts, memories/revisions/relations, personality/behavior, background tasks/events,
    and audit events.
  - `000004_memory_active_unique`: partial unique index on normalized content for
    `active` and `pending` memories to make duplicate prevention concurrency-safe.
- Core remains the sole PostgreSQL owner; the Python runtime has no PostgreSQL driver.
- Repositories use interfaces with in-memory and PostgreSQL adapters. Memory create/update
  run in a transaction so a failed revision insert rolls back the memory change; unique
  violations map to `ErrDuplicate`.
- Provider policy stores only non-secret metadata and `api_key_env`, never credentials.
- Integration coverage is provided by `apps/core/internal/integration` under the
  `integration` build tag and requires `FALA_TEST_DATABASE_URL`. Tests create and drop a
  unique isolated schema per test, run embedded migrations with a schema-scoped
  `search_path`, and cover restart persistence, transaction rollback, duplicate/claim
  concurrency, and auth lifecycle. Live execution remains pending because no local
  PostgreSQL credentials were available in this environment.

## 2. Provider integration audit

- `openai_compatible` supports bearer authentication from an environment variable,
  request payload normalization, text/content-part response parsing, and usage
  normalization.
- Every request uses a bounded timeout and bounded per-target retries. `429` honors
  `Retry-After` (seconds or HTTP date) capped by
  `FALA_AI_RUNTIME_PROVIDER_MAX_RETRY_AFTER_SECONDS` (0–300, default 30).
- Retryable failures: `408`, `429`, `5xx`, transport/timeout, malformed/empty responses.
  Non-retryable failures: auth `401/403`, other `4xx`, missing credentials/configuration.
- Errors normalize to sanitized `ProviderError` codes without upstream response bodies or
  credentials; fallback routes to the next enabled provider/model and records attempt
  metadata.
- Provider policy validation in Go and Python requires `api_key_env` to match
  `^FALA_PROVIDER_[A-Z0-9_]{1,48}$`, rejects unknown fields including literal `api_key`,
  rejects credentials/query/fragment in `base_url`, and excludes disabled providers from
  routing.
- Mocked transport tests cover success, auth/4xx/5xx/timeout/network failures, retry-after
  parsing/capping, malformed/empty responses, fallback, disabled-provider exclusion, and
  secret-field rejection. An opt-in live smoke test exists and skips without explicit
  operator-provided credentials.

## 3. Memory quality audit

- Runtime extraction is heuristic and proposes only explicit remember requests or
  high-confidence durable patterns; secrets are never proposed, questions and transient
  remarks are filtered, candidates are bounded per turn, and runtime never persists.
- Core decides persistence: category/length/secret/confidence checks, max three stored per
  turn, duplicate checks across active and pending memories, and provenance links to the
  source conversation/message.
- Sensitive content is marked `sensitive` + `restricted`. Implicit sensitive/restricted
  extractions remain `pending` and are excluded from retrieval until owner approval;
  rejection is a soft-delete. Explicit owner memories are active but restricted and
  excluded from normal retrieval unless restricted scope is explicitly requested.
- Updates and approval/rejection create immutable revisions; deletion is soft (`deleted`)
  and hides memories from retrieval/lists while preserving history and relations.
- Unit tests cover extraction, classification, secret rejection, pending approval,
  restricted search, duplicate create/update, soft-delete history, contextual/category
  retrieval, and restart over shared persistence. PostgreSQL integration tests cover
  persistence across service rebuild, rollback, and concurrency when credentials exist.

## 4. Security boundary audit

- Owner API routes require a persistent DB-backed session token via HttpOnly SameSite=Lax
  cookie or Bearer header; logout revokes the session. PIN verification uses Argon2id with
  5-failure/30-minute lockout, 1-year PIN expiry, and persisted lockout state.
- Internal Core and runtime endpoints require `X-Internal-Service-Token` with
  constant-time comparison and fail closed when unset. Runtime `/healthz` is public; docs
  are disabled by default.
- Memory approve/reject/delete/update/search routes are inside the owner-authenticated
  group. Tests exercise unauthenticated and invalid-token access across all protected route
  families.
- Audit events cover auth, memory lifecycle/approval/rejection, provider policy changes,
  conversation/task actions, and other owner-visible mutations.
- Both services avoid logging request bodies, credentials, or connection URLs. Python
  structured logging recursively redacts sensitive keys/text in nested mappings and lists
  (including `Authorization`, tokens, API keys, cookies, and credentials).
- Remaining external verification: live PostgreSQL harness execution and live
  OpenAI-compatible provider smoke test require operator-supplied environment credentials.
  No credentials were created, requested from third parties, or logged.

## 5. Verdict

Implemented and unit-tested across Go, Python, Dashboard, and real-runtime E2E. PostgreSQL
integration tests are implemented and compile under the `integration` tag but are skipped
in this environment due to missing database credentials. External LLM integration is
mocked-tested; live verification is pending an operator-provided key and endpoint.
