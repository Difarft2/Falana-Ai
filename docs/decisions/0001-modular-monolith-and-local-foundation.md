# ADR 0001 — Modular Monolith and Local Foundation

- Status: Accepted
- Date: 2026-12-29

## Context

FALA needs a maintainable local foundation that allows an AI runtime to evolve alongside a
central orchestrator without prematurely introducing distributed-system complexity.

## Decision

- Use a **modular monolith** centered on Go (`apps/core`) as the orchestrator, domain owner,
  and sole PostgreSQL boundary.
- Keep the AI layer in a separate Python process (`apps/ai-runtime`) for model/runtime
  ecosystem compatibility, communicating through explicit contracts rather than sharing
  database access.
- Keep the dashboard as a static Vue 3 + Vite SPA (`apps/dashboard`) and retain TailAdmin
  Vue UI primitives.
- Use pnpm workspaces at the repository root for the dashboard and future JS/TS packages.
- Use `uv` with a project-local Python 3.14 virtual environment for the AI runtime.
- Use native PostgreSQL 18.7 for local development; do not add containers, Redis, Kafka,
  Kubernetes, or other infrastructure without a demonstrated requirement.
- Do not extract components into independent services until operational pressure justifies
  it.

## Consequences

- Simple local development: one Go process, one Python process, one static frontend, one
  native database.
- Future extraction is possible because boundaries are explicit, but no service discovery,
  queueing, or distributed transactions are introduced now.
- Deployment topology (containerization, reverse proxy, process supervision) remains open.
