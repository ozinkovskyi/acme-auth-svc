# OAuth2 flow

acme-auth-svc implements **OAuth 2.0 Authorization Code with PKCE** (RFC 7636). No implicit grant, no client credentials, no resource owner password.

## Sequence

```
client                            acme-auth-svc                  user
  │                                     │                           │
  │  GET /oauth/authorize               │                           │
  │  ?client_id=...                     │                           │
  │  &code_challenge=...                │                           │
  │  &code_challenge_method=S256        │                           │
  ├────────────────────────────────────►│                           │
  │                                     │  render login page        │
  │                                     ├──────────────────────────►│
  │                                     │  POST /login (credentials)│
  │                                     │◄──────────────────────────┤
  │  302 redirect with code+state       │                           │
  │◄────────────────────────────────────┤                           │
  │                                     │                           │
  │  POST /oauth/token                  │                           │
  │  grant_type=authorization_code      │                           │
  │  &code=...                          │                           │
  │  &code_verifier=...                 │                           │
  ├────────────────────────────────────►│                           │
  │                                     │  verify PKCE              │
  │  200 { access_token, refresh_token }│                           │
  │◄────────────────────────────────────┤                           │
```

## Token shapes

**Access token** — JWT, 15-minute TTL. Claims:
- `sub` — user id
- `iat`, `exp` — standard
- `scope` — space-separated scope list

**Refresh token** — opaque UUID, 30-day TTL, single-use. Rotated on every refresh — the old one becomes invalid the moment a new one is issued. See [session-lifecycle.md](./session-lifecycle.md) for details.

## PKCE specifics

- `code_challenge_method` must be `S256`. We reject `plain`.
- `code_verifier` length: 43-128 chars (per RFC).
- The auth code is single-use AND expires in 60 seconds.

## Why not just bearer tokens forever?

Refresh-token rotation gives us a revocation primitive without database lookups on every request. When a refresh token is stolen and used by an attacker, the legitimate client's next refresh fails — that's the signal to invalidate the entire session.

See [runbook.md](./runbook.md) §"Stolen refresh token" for the response procedure.
