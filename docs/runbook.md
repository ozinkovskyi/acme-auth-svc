# Runbook

## Schema (Postgres)

```sql
CREATE TABLE users (
  id              text PRIMARY KEY,
  email           text NOT NULL UNIQUE,
  email_verified  boolean NOT NULL DEFAULT false,
  password_hash   text NOT NULL,
  name            text,
  created_at      timestamptz NOT NULL DEFAULT now(),
  updated_at      timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX users_email_idx ON users(email);
```

Sessions and refresh tokens live in Redis — see [session-lifecycle.md](./session-lifecycle.md).

## Common incidents

### Stolen refresh token

**Symptom**: a user reports unexpected log-outs OR we see two distinct IPs using the same refresh chain.

**Response**:
1. Revoke the session (`POST /sessions/{id}/revoke`).
2. Force password reset for the user.
3. Audit recent activity — look for `users.updated_at` changes the user didn't initiate.
4. Notify the user via their verified email.

### Database lock contention on `users` table

**Symptom**: P99 latency on `/oauth/token` jumps to >500ms.

**Response**:
1. Check `pg_stat_activity` for blocking queries.
2. Most common cause: a long-running migration. If so, the migration runbook applies.
3. As a circuit-breaker, the gateway can fall back to cached user records (5-min TTL) for read-only endpoints. Toggle via env var `AUTH_USERS_CACHE_FALLBACK=1`.

### JWT signing key compromise

**Worst case**: someone exfiltrated `JWT_PRIVATE_KEY`.

**Response**:
1. Rotate the signing key immediately (Kubernetes secret + rolling restart).
2. All existing access tokens become invalid (they fail signature verification).
3. All clients re-auth via the refresh-token flow.
4. If refresh tokens are ALSO suspected compromised, force-revoke all sessions (`UPDATE sessions SET revoked=true`).

## Health checks

- `/health` returns `{"status":"ok"}` if the process is up.
- Kubernetes liveness probe hits `/health` every 10s with a 2s timeout.
- Readiness probe additionally pings Postgres + Redis.

## SLO

- 99.5% of `/oauth/token` requests under 100ms (p99).
- 99.9% of `/users/{id}` requests under 50ms (p99).
- 99.95% uptime monthly.

## Rate limiting

`/oauth/token` is rate-limited to 10 req/min per client-ip. Exceeding returns 429.
