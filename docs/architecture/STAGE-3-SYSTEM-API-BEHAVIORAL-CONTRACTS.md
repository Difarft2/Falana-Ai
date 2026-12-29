# Stage 3 — System, API, and Behavioral Contracts

**Status:** Architecture contract for the current FALA foundation. This document describes
component responsibilities and externally observable behavior; implementation details and
endpoint schemas remain governed by the source code and API types.

## 1. System boundary

FALA has one central policy authority: the Go Core.

| Component | Owns | Must not own |
|---|---|---|
| Go Core | Owner auth, authorization, domain policy, orchestration, durable state, task lifecycle, audit | Model-specific inference implementation |
| Python AI Runtime | Prompt/context assembly, provider adapters, inference, response normalization, candidate extraction | Owner auth authority, PostgreSQL, durable memory decisions |
| Dashboard | Presentation, forms, client-side navigation, API calls | Authorization decisions, domain policy, direct DB access |
| Future platform adapters | Platform-specific message/event translation | Independent memory or identity stores |

All interfaces (dashboard or future messaging adapters) must converge on the same Core owner,
conversation, memory, personality, and behavior state.

## 2. Core-to-Runtime contract

- Core initiates Runtime requests over the configured internal HTTP endpoint.
- Internal calls carry the service authentication token and request correlation metadata.
- Runtime fails closed when the internal token is absent or invalid.
- Core supplies provider configuration as non-secret policy only: provider name/type,
  base URL, environment-variable key reference, model list, enabled state, and priority.
- Literal credentials, owner PINs, session cookies, database URLs, and arbitrary secret
  fields must never be included in provider policy payloads.
- Runtime resolves API keys from its own process environment. The `api_key_env` name is
  constrained by validation in both services.
- Provider retries, timeouts, and fallback are bounded. Errors returned to Core must be
  normalized and sanitized; raw upstream bodies and credentials must not leak into logs
  or owner-visible responses.

## 3. Owner authentication and authorization

- Initial owner setup is a controlled bootstrap operation; there is no public multi-user
  registration flow.
- Owner credentials are stored as a password/PIN hash using the configured Argon2id
  parameters, never as plaintext.
- Authentication failure handling includes bounded attempts and temporary lockout.
- Owner-only APIs require a valid owner session or explicitly supported owner credential
  mechanism. Public exceptions must be limited to setup/status/login/logout and health
  routes as defined by the router.
- Internal service authentication is separate from owner authentication. An internal token
  must never grant owner privileges.
- Dashboard authorization is only a convenience layer; Core middleware and handlers are
  authoritative.

## 4. Conversation and memory behavior

- Conversation messages are the record of dialogue. They are not interchangeable with
  permanent memories.
- Runtime may propose memory candidates, but Core owns the decision to persist, reject,
  scope, approve, expire, or delete them.
- Secret-like candidates are rejected. Low-confidence, transient, or question-shaped
  candidates should not become durable facts by default.
- Implicit sensitive/restricted candidates remain pending and unavailable to normal
  retrieval until the owner approves them.
- Restricted memories require an explicit permitted retrieval scope.
- Soft deletion removes a memory from active lists/retrieval while retaining its revision
  history for auditability.
- Duplicate prevention must cover both active and pending records under concurrency.

## 5. Personality and companion behavior

- Fala's fixed core identity is immutable through ordinary profile updates.
- Adaptive personality may adjust approved traits (for example warmth, humor, expression,
  and interaction style) within validated bounds; it must not replace the core identity.
- Behavior profiles and proactive rules are separate from personality traits.
- Proactive initiation, activity companionship, contextual suggestions, project follow-up,
  and interaction continuity are permitted only through explicitly configured signals and
  integrations.
- Quiet hours, cooldowns, frequency caps, capability permissions, and owner controls must
  be enforced by Core, not merely described in prompts.
- No hidden monitoring, unrestricted background observation, or unbounded autonomous
  action is allowed.

## 6. Background task contract

- Task types must be registered with a Core-side handler before they can be scheduled or
  executed.
- Tasks have explicit lifecycle states and lifecycle events.
- Execution is bounded by a configured timeout; retries/backoff and cancellation must be
  observable.
- Cancellation must be cooperative and recorded with its origin.
- A task handler must not silently expand its own permissions or create arbitrary new task
  types.

## 7. Dashboard API boundary

- Dashboard requests use the Core API and the owner authentication mechanism.
- Dashboard must not call PostgreSQL or bypass Core policy by calling Runtime directly.
- API response types belong in the dashboard API type layer and should reflect the actual
  Core contract.
- Client-side route guards improve navigation only; server-side authorization is mandatory.
- API documentation endpoints follow the environment-specific security policy in
  `docs/security/security-baseline.md`.

## 8. Logging, errors, and observability

- Core and Runtime emit structured logs.
- Never log PINs, tokens, provider keys, cookies, database URLs, raw request bodies, or
  unredacted upstream provider responses.
- Correlate internal requests and background task lifecycle events without exposing
  secret material.
- Public errors should be stable and useful without disclosing stack traces, credentials,
  internal network topology, or database connection details.

## 9. Contract evolution

- Update Core handlers, Runtime schemas, dashboard API types, tests, and documentation
  together when a contract changes.
- Prefer additive, backward-compatible changes where practical.
- Breaking changes require an explicit migration plan and coordinated updates to every
  caller.
- Do not create a new service boundary or platform adapter as part of a contract-only
  change without explicit approval.

## 10. Source of truth

This document is the behavioral/system-level contract. Actual endpoint paths, request and
response schemas, database migrations, feature flags, and configuration defaults are
defined by the implementation and its tests. When a mismatch is found, verify the code,
update this document, and record any unresolved design decision rather than guessing.
