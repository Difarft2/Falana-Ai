# Core Module Boundaries

`apps/core` is a modular monolith. Packages are organized so future domain modules can
evolve independently without turning into separate services prematurely.

## Current layout

```text
apps/core/
├── cmd/
│   ├── fala-core/       # HTTP server entrypoint and dependency wiring
│   └── fala-migrate/    # Migration runner entrypoint
├── internal/
│   ├── config/          # Environment-based configuration
│   ├── logging/         # slog JSON logger
│   ├── database/        # pgx pool and golang-migrate runner
│   ├── httpapi/         # Chi router, middleware, health/readiness handlers
│   ├── idgen/           # ID generation helper
│   ├── app/             # Application composition, HTTP handlers, chat flow
│   └── modules/         # auth, conversation, memory, personality, behavior, orchestration, tasks, audit
└── migrations/          # Embedded SQL migration files
```

## Dependency rules

1. `cmd/*` wires configuration, logging, database, and HTTP layers. Keep wiring here, not
   in package initializers.
2. Platform packages (`config`, `logging`, `database`, `httpapi`) must not import future
   domain modules.
3. Future domain modules live under `internal/modules/<module-name>/`. A module may define
   its domain types, service interfaces, and persistence adapters inside its own package.
4. Modules must not import each other's internal implementation. Cross-module work is
   coordinated through explicit application interfaces or shared contracts.
5. Only the core owns PostgreSQL. The Python AI runtime must not import or depend on a
   PostgreSQL driver; it uses explicit HTTP/contract interfaces to the core.
6. Avoid `pkg/` or generic utility packages until a concrete shared need exists.

## Implemented modules

- `auth`: Argon2id owner PIN, lockout, expiry, sessions.
- `conversation`: conversations and messages.
- `memory`: permanent memory engine with revisions, relations, retrieval, candidates.
- `personality`: immutable core identity and versioned adaptive profiles.
- `behavior`: profiles, quiet hours, proactive policy and trigger lifecycle.
- `orchestration`: provider policy, runtime HTTP client, tracked AI tasks and attempts.
- `tasks`: persistent background task queue, worker handlers, retries and events.
- `audit`: owner-visible security and lifecycle events.

Each module keeps its own repository interface with PostgreSQL and in-memory adapters.
`internal/app` composes modules and mounts HTTP handlers; modules do not import each other's
internal implementation.

## Health endpoints

- `GET /healthz` — liveness; returns `200` when the process is serving and does not depend
  on PostgreSQL configuration or connectivity.
- `GET /readyz` — readiness; reports `503` with `database: "not_configured"` when
  `FALA_DATABASE_URL` is unset, `503` with `database: "unavailable"` when configured but the
  ping fails, and `200` with `database: "ok"` when healthy. A temporary startup ping
  failure does not stop the HTTP server, so readiness can report recovery later.
