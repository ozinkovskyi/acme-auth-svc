# acme-auth-svc

OAuth2 + session management for the Acme Workflow platform. Issues JWT access tokens, manages refresh-token rotation, and owns the canonical `users` table.

## Architecture

```
acme-api-gateway ──► acme-auth-svc (JWT verify, /users/{id})
acme-billing-svc ──► acme-auth-svc (verify ownership before charging)
acme-workflows-engine ──► acme-auth-svc (verify ownership before run)
```

This service is a **leaf** — it doesn't call any other internal service. It only talks to Postgres + Redis.

## Quickstart

```bash
go run ./cmd/server
```

Listens on `:4001` by default. Required env:
- `DATABASE_URL` — Postgres connection string
- `REDIS_URL` — Redis for session/token storage
- `JWT_PRIVATE_KEY` — for signing access tokens

## Docs

- [OAuth2 flow](./docs/oauth-flow.md) — authorization code + PKCE
- [Session lifecycle](./docs/session-lifecycle.md) — refresh token rotation
- [Runbook](./docs/runbook.md) — incident response, common issues

Full platform docs: [acme-docs](https://github.com/ozinkovskyi/acme-docs)
