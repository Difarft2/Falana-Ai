# FALA Documentation

This directory is the public documentation index for Falana AI. It describes the current
implementation, architecture boundaries, development workflow, security controls, and
known verification gaps. Keep credentials, personal data, and private local notes out of
the repository.

## Architecture

- [Architecture overview](architecture/overview.md) — system components, responsibilities,
  trust boundaries, and current deployment scope.
- [Core module boundaries](architecture/core-modules.md) — Go modular-monolith structure
  and dependency rules.
- [Stage 3 — System, API, and behavioral contracts](architecture/STAGE-3-SYSTEM-API-BEHAVIORAL-CONTRACTS.md)
  — component contracts, API boundaries, owner/security behavior, and companion rules.
- [Stage 4 — Domain and data architecture](architecture/STAGE-4-DOMAIN-DATA-ARCHITECTURE.md)
  — domain ownership, logical entities, relationships, and persistence boundaries.

## Decisions

- [ADR 0001 — Modular monolith and local foundation](decisions/0001-modular-monolith-and-local-foundation.md)
- [ADR 0002 — Dashboard template integration](decisions/0002-dashboard-template-integration.md)

## Development

- [Local development setup](development/setup.md)
- [Implementation status](development/implementation-status.md) — implemented scope and
  separate unit, integration, E2E, and live verification status.
- [Dashboard template inventory](development/dashboard.md)

## Security and audit

- [Security baseline](security/security-baseline.md)
- [Integration audit report](audit/integration-audit-report.md)
- [Phase 1 audit](audit/phase-1-audit.md)

## Documentation rules

- Keep implementation status factual and date/version-aware.
- Label conceptual target models separately from tables that actually exist in migrations.
- Do not describe planned platform adapters, deployment, or CI/CD as implemented.
- Never commit `docs/PERSONALITY_SPEC.md`, credentials, personal data, or private local notes.
