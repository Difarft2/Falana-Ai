# Implementation Status — Phases 2–8 and Phases A–E Closure

This document records what is implemented and exactly how it was validated. It separates
unit, integration, E2E, live-environment verification, and pending external dependencies.

## Implemented

### Phase 2 — AI orchestration & provider architecture

- Provider-agnostic Python runtime with `echo` and `openai_compatible` providers,
  registry routing, explicit Core provider/model preferences, task routing policy,
  bounded per-target retries with backoff, `Retry-After` handling capped by configuration,
  and fallback reporting.
- Core owns non-secret provider policy (`name`, `kind`, `base_url`, `api_key_env`, models,
  enabled, priority) and AI task tracking with attempts and sanitized errors. Chat requests
  carry current policy to the runtime, which validates it, rejects secrets/unknown fields,
  excludes disabled providers from routing, and resolves API keys only from named
  environment variables.
- Provider policy validation in Go and Python restricts `api_key_env` to
  `^FALA_PROVIDER_[A-Z0-9_]{1,48}$`, rejects embedded credentials/query/fragment in
  `base_url`, and refuses literal secret fields.
- Core→runtime internal HTTP contract uses `X-Internal-Service-Token` (constant-time
  compare, fail-closed when unset) with request ID propagation.

### Phase 3 — Conversation lifecycle

- Persistent conversations/messages with create, list, get, rename, archive, delete, and
  message append.
- Chat stores the user message, sends bounded history to the runtime, stores the assistant
  message with provider/model latency and fallback metadata, and records AI task state.
- Conversation history remains separate from permanent memory and temporary context.

### Phase 4 — Permanent memory engine

- Core memory service with categories, confidence, importance, sensitivity, permission
  scopes, immutable revisions, relations, expiry/archive maintenance, duplicate detection,
  and secret rejection.
- Runtime proposes candidates only; Core decides persistence (explicit or high-confidence
  durable categories, max 3/turn). Implicit sensitive/restricted candidates are `pending`
  and excluded from retrieval until owner approval via
  `POST /api/v1/memories/{id}/approve` or rejection via `/reject`.
- Explicit sensitive memories remain active but restricted and require restricted-scope
  retrieval. Soft delete (`deleted`) hides memories from retrieval/lists while preserving
  revisions and relations.
- Concurrency-safe dedupe covers `active` and `pending` memories via partial unique index
  `idx_memories_active_pending_content_unique` (`000004_memory_active_unique`); API
  create/update map duplicates to HTTP 409 `memory_duplicate`.

### Phase 5 — Personality & companion behavior

- Fixed core identity (Fala, Personal AI Companion, Friend First Assistant Second) enforced
  in Go and Python; reserved-field updates return HTTP 422 `immutable_core_identity`.
- Versioned adaptive profiles with tone and 0–10 trait validation in Core; Python sanitizes
  and clamps again.
- Versioned behavior profiles (`default`, `quiet`, `friendly`, `custom`), quiet hours,
  cooldown, daily proactive limits, prohibited hidden-monitoring rejection, and trigger
  lifecycle transitions.

### Phase 6 — Dashboard integration

- Vue dashboard API client over same-origin `/api/v1`, owner auth store, router guard,
  sign-in/setup screens, and views for overview, conversations/chat, memories (pending
  filter and approve/reject actions), personality, behavior, providers, tasks, and
  system/audit.
- Vite dev proxy forwards `/api` to `127.0.0.1:8080`; session cookie stays HttpOnly.
- TailAdmin primitives preserved with logical RTL-aware properties and dark mode classes.

### Phase 7 — Background tasks

- Persistent task queue with `queued`, `scheduled`, `running`, `succeeded`, `failed`,
  `cancelled` statuses, cancellation requests, retries/backoff, and lifecycle events.
- Task creation restricted to registered handler types for owner and internal endpoints;
  cancellation events record the previous status. Polling worker uses
  `FALA_TASK_WORKER_ENABLED`; handler execution timeout is
  `FALA_TASK_TIMEOUT_SECONDS` (1–600, default 45).
- Built-in handlers: `noop`, `memory_maintenance`, `proactive_check`.

### Phase A–E hardening and closure

- **Phase A (PostgreSQL harness):** `database.MigrateSchema` applies embedded migrations in
  a dedicated schema. `apps/core/internal/integration` (build tag `integration`,
  `FALA_TEST_DATABASE_URL`) creates a unique schema per test, migrates it, and drops only
  that schema. Tests cover app flow persistence across service rebuild (restart), memory
  revisions/relations/approval/soft-delete, transaction rollback, concurrent duplicate
  memory prevention, concurrent task claiming, and auth lockout/session lifecycle.
- **Phase B (OpenAI-compatible):** robust response parsing (text or content parts), usage
  normalization, timeout/network/status error normalization, retry-after parsing/capping,
  bounded retries, fallback, strict policy validation, and an opt-in live smoke test
  (`apps/ai-runtime/tests/test_live_smoke.py`).
- **Phase C (Memory quality):** tests for classification, secret rejection, question/transient
  filtering, sensitive/restricted handling, pending approval/rejection, duplicates
  (including concurrency), contextual/category retrieval, revisions, soft deletion, and
  restart consistency. Runtime logging redaction now recursively covers nested lists.
- **Phase D (Security review):** documented in `docs/audit/integration-audit-report.md` and
  `docs/security/security-baseline.md`; tests cover provider secret/env validation,
  disabled-provider exclusion, owner authorization across protected routes, internal token
  fail-closed behavior, memory restricted scope/approval, audit events, and log redaction.
- **Phase E (Integrated validation):** all checks listed below were run after the final
  changes.

## Validation status

### Implemented

All features and hardening items described above.

### Unit tested

- Go: `gofmt -l .` (clean), `go vet ./...`, `go test ./...`, `go build ./...` all pass.
  Includes app/auth/memory/orchestration/personality/behavior/tasks/config/database/httpapi
  unit tests and security tests.
- Python: `uv run pytest` passes (66 passed, 1 skipped live smoke test), `uv run ruff check .`
  passes, `uv lock --check` passes. Provider transport is tested with `httpx.MockTransport`
  plus registry retry/fallback tests.
- Dashboard: `pnpm --dir apps/dashboard type-check`, `lint`, and `build` pass.

### Integration tested

- PostgreSQL integration tests are implemented and compile (`go vet -tags=integration
  ./internal/integration`), but execution is **skipped** in this environment because
  `FALA_TEST_DATABASE_URL` is unset and no PostgreSQL credentials were available. The
  harness was verified to skip cleanly under `go test -tags=integration ./internal/integration`.
- Run when credentials exist:
  `FALA_TEST_DATABASE_URL='postgres://.../fala_test?sslmode=disable' go test -tags=integration ./internal/integration -v`.
  Use an isolated development/testing database; the harness creates/drops only its own
  random `fala_it_*` schema.

### E2E tested

- `go test -tags=e2e ./internal/app -run TestE2EPhase8FlowWithRealRuntime -v` passes with
  the real Python runtime process and Core HTTP API, covering setup PIN, provider policy
  propagation/secret rejection, conversation chat, memory extraction/retrieval, personality
  immutability/update, behavior triggers, tasks, memory revision/relation, and simulated
  restart over shared in-memory repositories.

### Live environment verified

- Python runtime process runs locally (used by E2E) and dashboard build/type/lint complete.
- No live PostgreSQL persistence run was performed (credentials unavailable).
- No live external LLM provider call was performed (no operator-provided API key/endpoint).

### Pending external dependency

- **Live PostgreSQL integration:** requires an operator-provided development/testing database
  role and `FALA_TEST_DATABASE_URL` (or local `.env` with `FALA_DATABASE_URL` for manual
  migration checks). Do not use production or modify server configuration.
- **Live OpenAI-compatible smoke test:** requires operator-provided endpoint, model, and
  credential env var. Example:
  `FALA_LIVE_PROVIDER_BASE_URL=... FALA_LIVE_PROVIDER_MODEL=... FALA_PROVIDER_LIVE_KEY=... uv run pytest tests/test_live_smoke.py -v`
  (default key env name `FALA_PROVIDER_LIVE_KEY`, overridable via
  `FALA_LIVE_PROVIDER_API_KEY_ENV`). The test never prints the credential.
- **Platform adapters, shared packages, deployment/CI:** intentionally not implemented.
