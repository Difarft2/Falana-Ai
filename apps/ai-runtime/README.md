# FALA AI Runtime

Minimal FastAPI foundation for the Falana AI runtime.

- Managed with `uv` and a project-local `.venv` (Python 3.14).
- Provides configuration via `FALA_AI_RUNTIME_*` environment variables; when started
  from this directory, `pydantic-settings` also loads an ignored local `.env` (process
  environment takes precedence; see `.env.example`).
- Provides JSON logging and a `/healthz` endpoint.
- Does not integrate any AI providers, models, or large ML frameworks yet.
- Does not connect to PostgreSQL.

See `docs/development/setup.md` for commands.
