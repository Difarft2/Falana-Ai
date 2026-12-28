# Infrastructure

This directory is reserved for local infrastructure configuration and future deployment
configuration.

## Current state

- No Docker Compose stack, reverse proxy, or container definitions exist yet.
- PostgreSQL 18.7 is installed natively by the developer and is not managed here.
- The Go core, Python AI runtime, and Vue dashboard run directly on the local machine
  during development.
- Do not add Redis, Kafka, Kubernetes, or other infrastructure without a demonstrated
  requirement and approval.

## Local PostgreSQL notes

- Existing native service is used as-is; do not initialize another cluster or modify system
  configuration.
- The existence of a FALA role/database is not assumed. Documentation uses `fala_app` /
  `fala` as non-superuser application role and database placeholders, and requires
  verification by a PostgreSQL administrator before use.
- See `docs/development/setup.md` for verification and creation SQL commands using
  placeholders. Never commit real credentials; set passwords interactively with
  `\password` and keep connection strings only in local ignored `.env` files.

## Open decision

The final deployment topology (for example, whether the services are later packaged into
containers behind Nginx) is intentionally undecided at this foundation stage.
