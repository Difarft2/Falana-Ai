# Stage 4 — Domain and Data Architecture

**Status:** Domain architecture reference. The logical model below separates current
implemented persistence from conceptual entities that may be introduced later. It is not
a database migration specification.

## 1. Ownership principles

- PostgreSQL is the durable store for FALA.
- Only the Go Core owns database connections, migrations, transactions, and repositories.
- Python Runtime may return inference results and memory candidates, but cannot persist
  domain state.
- Dashboard and future platform adapters use Core APIs; they do not access tables.
- Domain modules own their records and repository interfaces. Cross-domain workflows are
  coordinated by Core application services.

## 2. Domain boundaries

| Domain | Responsibility | Logical records |
|---|---|---|
| Owner & Auth | Single-owner identity, PIN lifecycle, sessions, lockout | owner profile, owner credentials, auth sessions, auth events |
| Conversation | Dialogue threads and ordered messages | conversations, messages, attachments |
| AI Orchestration | Provider policy, routing, execution tracking | providers, models, AI tasks, execution attempts |
| Permanent Memory | Durable facts/preferences, provenance, scope, revisions | memories, memory sources, relations, revisions |
| Personality | Fixed identity and controlled adaptive profiles | personality profiles, versions |
| Companion Behavior | Permissions, behavior modes, proactive triggers/deliveries | behavior profiles, rules, versions, triggers, events, deliveries |
| Background Tasks | Registered task execution and lifecycle | background tasks, task events |
| Audit & Settings | Security/audit trail and owner-controlled settings | audit events, system settings |

The table names are conceptual labels. Use the actual migration files and repository code to
determine which physical tables exist in a given revision.

## 3. Core entities and relationships

### Owner and authentication

- One owner profile represents the installation owner.
- Owner credentials are separate from the profile so authentication material can be
  rotated without rewriting identity data.
- Sessions represent authenticated owner access and have explicit expiry/revocation
  semantics.
- Authentication events record security-relevant outcomes such as lockout and session
  lifecycle.

Conceptual relationship: one owner has credential history and multiple sessions; sessions
may produce audit/authentication events.

### Conversations

- A conversation belongs to the owner and contains ordered messages.
- Each message has a role, content, timestamps, and optional execution metadata.
- Conversation deletion must respect referential integrity; child messages are not left
  orphaned.
- Attachments are a future/extension entity and must have explicit ownership, type,
  storage reference, size limits, and retention policy before implementation.

Conceptual relationship: owner 1:N conversations; conversation 1:N messages; message 1:N
attachments (when attachment persistence is implemented).

### AI orchestration

- Provider configuration stores only non-secret metadata and references a secret by
  environment-variable name.
- Model selection is policy-driven; disabled providers must not be eligible for routing.
- Each AI task represents one logical operation; execution attempts represent individual
  provider/model attempts and fallback outcomes.
- Provider API keys remain in Runtime environment configuration and are never persisted
  as Core provider records.

Conceptual relationship: provider 1:N models; conversation/message workflows may create
AI tasks; task 1:N execution attempts.

### Permanent memory

- A memory is a durable candidate accepted by Core policy.
- Memory records include category, content, confidence/importance, sensitivity, permission
  scope, status, and lifecycle timestamps as supported by the current schema.
- Provenance/source records explain where a memory originated.
- Revisions preserve changes over time; relations connect semantically related memories.
- Pending approval is a lifecycle state, not a separate trust boundary: pending records
  must remain unavailable to ordinary retrieval.
- Soft deletion hides a record from active retrieval while retaining history.

Conceptual relationship: memory 1:N revisions; memory N:M memory relations; memory 1:N
sources. Exact relation cardinality and foreign keys are defined by migrations.

### Personality and behavior

- Fixed core identity is distinct from adaptive personality values.
- Personality profiles and versions hold approved adaptive traits and their history.
- Behavior profiles and versions hold interaction modes and proactive permissions.
- Proactive triggers are evaluated under explicit capabilities, quiet hours, cooldowns,
  and frequency limits; events and deliveries record lifecycle outcomes.
- Personality controls how Fala expresses herself; behavior controls when and how she may
  initiate or continue an interaction. These domains must not be collapsed.

### Background tasks and audit

- Background tasks are accepted only for registered handler types.
- Task events record state changes, retries, cancellation, and completion/failure.
- Audit events capture security-sensitive and owner-relevant actions without storing
  secrets or unnecessary message content.

## 4. Logical data model

The following names are a conceptual inventory, not a promise that every item has a
physical table today:

```text
owner_profile
  ├── owner_credentials
  ├── auth_sessions
  └── auth_events

owner_profile
  └── conversations
        └── messages
              └── message_attachments (future/optional)

AI providers
  └── provider_models
        └── AI execution policy
              └── ai_tasks
                    └── ai_execution_attempts

memories
  ├── memory_sources
  ├── memory_revisions
  └── memory_relations

personality_profiles
  └── personality_versions

behavior_profiles
  ├── behavior_versions
  ├── behavior_rules
  └── proactive_triggers
        └── proactive_events
              └── proactive_deliveries

background_tasks
  └── background_task_events

system_settings
audit_events
```

## 5. Persistence and integrity rules

- Use foreign keys for owned child records and define deletion behavior intentionally.
- Use transactions when a domain operation changes multiple related records.
- Enforce uniqueness and deduplication in the database when concurrency can violate an
  application-only check.
- Keep revisions/history separate from current active projections where auditability is
  required.
- Use explicit status fields and timestamps for lifecycle transitions.
- Do not store secrets in provider records, memory records, task payloads, audit events,
  or logs.
- Use indexes that match owner-scoped lookup, lifecycle filtering, ordering, and retrieval.
- Keep migrations forward-only in practice: add new numbered migrations rather than
  editing an applied migration.

## 6. Current implementation versus future concepts

Implemented persistence is defined by:
- `apps/core/migrations/*.sql`
- `apps/core/internal/modules/*/postgres.go`
- domain service and integration tests under `apps/core/internal/modules` and
  `apps/core/internal/integration`

Conceptual or future entities in this document include (but are not limited to) message
attachments and any separately normalized provider/model, auth-event, personality-version,
behavior-rule, proactive-delivery, or settings tables that are not present in the current
migrations. Do not create them merely because they appear in this reference.

## 7. Schema change workflow

1. Confirm the domain owner and the data lifecycle requirement.
2. Inspect current migrations and repository implementations before designing a new table.
3. Add a new numbered up/down migration pair; never edit an applied migration.
4. Update the owning repository, service, API contract, and tests in the same scoped change.
5. Validate migration rollback and forward behavior against an isolated development/test
   database when credentials are available.
6. Update this document only when the logical model or ownership boundary changes.
