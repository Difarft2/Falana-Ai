# Falana AI (FALA)

**Falana AI** is a personal AI companion project. This repository is the source of truth for its architecture, specifications, and implementation.

> The repository is being prepared before application code is introduced. Application services are intentionally not scaffolded here.

## Architecture at a glance

FALA uses a lean **modular monolith** deployment with four containers:

| Component | Technology | Responsibility |
|---|---|---|
| `apps/core` | Go, Chi, SQLC, golang-migrate | Core API, domain logic, persistence boundary, and orchestration |
| `apps/ai-runtime` | Python 3.12+, FastAPI | AI/model runtime and Python-based integrations; no PostgreSQL driver |
| `apps/dashboard` | Nuxt 3, Vue 3, TypeScript, Tailwind CSS 4 | Web interface, built as static assets with pnpm |
| `infrastructure/compose` + `infrastructure/nginx` | Docker Compose, Nginx | Deployment configuration and static asset/API routing |

The deployment consists of **four containers**: PostgreSQL, FALA Core, AI Runtime, and Nginx. There is no Redis, no Node.js SSR container, and no deferred platform gateway, LiteLLM, or n8n service in this baseline.

## Repository layout

```text
.
├── .github/                 # Pull request and dependency automation config
├── apps/
│   ├── core/                # Go core service (implementation added later)
│   ├── ai-runtime/          # Python AI runtime (implementation added later)
│   └── dashboard/           # Static Nuxt dashboard (implementation added later)
├── docs/                    # Architecture and project specifications
└── infrastructure/
    ├── compose/             # Four-container deployment definition
    └── nginx/               # Nginx configuration
```

Directories for application and infrastructure code will be introduced with their corresponding implementation work; this foundation commit does not create empty service scaffolds.

## Branch and release flow

Use short-lived feature branches and promote changes through pull requests:

```text
feature/* -> develop -> staging -> main
```

- `develop`: daily integration target.
- `staging`: release validation.
- `main`: production-ready history.
- Do not push feature work directly to `staging` or `main`.
- Promote `develop` to `staging`, then `staging` to `main`, through reviewed pull requests.

## Documentation

Project architecture, decisions, and specifications belong in `docs/`. Do not commit private local notes or personality specifications. Use explicitly reviewed, sanitized examples when an example document is needed.

## Security

See [SECURITY.md](SECURITY.md). Never commit credentials, API keys, access tokens, PIN hashes, or real environment files. Keep local configuration in ignored `.env` files and provide sanitized templates only when needed.
